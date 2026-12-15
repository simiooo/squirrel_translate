package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/simiooo/squirrel_translate/internal/core"
	"github.com/simiooo/squirrel_translate/internal/credentials"
)

type memoryKeys struct {
	mu     sync.Mutex
	values map[string]string
}

func (m *memoryKeys) GetProviderKey(providerID string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	value, ok := m.values[providerID]
	if !ok || value == "" {
		return "", credentials.ErrNotFound
	}
	return value, nil
}

func (m *memoryKeys) SetProviderKey(providerID, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.values == nil {
		m.values = map[string]string{}
	}
	if key == "" {
		delete(m.values, providerID)
		return nil
	}
	m.values[providerID] = key
	return nil
}

func (m *memoryKeys) DeleteProviderKey(providerID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.values, providerID)
	return nil
}

func sseTextServer(t *testing.T, chunks []string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		for _, chunk := range chunks {
			payload, _ := json.Marshal(map[string]any{
				"choices": []map[string]any{{"delta": map[string]string{"content": chunk}, "index": 0}},
			})
			fmt.Fprintf(w, "data: %s\n\n", payload)
		}
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{},\"finish_reason\":\"stop\",\"index\":0}]}\n\n")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
}

func newTestService(t *testing.T, endpoint string) (*Service, *memoryKeys) {
	t.Helper()
	svc, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	keys := &memoryKeys{values: map[string]string{"deepseek": "test-key"}}
	svc.Keys = keys
	cfg := core.DefaultConfig()
	cfg.Providers[0].BaseURL = endpoint
	if err := svc.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	return svc, keys
}

func TestProviderAndModelManagementIsTransactional(t *testing.T) {
	svc, keys := newTestService(t, "http://127.0.0.1:1")
	key := "secret-key"
	provider, err := svc.AddProvider(ProviderInput{ID: "custom", Name: "Custom", BaseURL: "https://example.com/v1", APIKey: &key})
	if err != nil || provider.ID != "custom" {
		t.Fatalf("add provider: %+v %v", provider, err)
	}
	if configured, err := svc.ProviderKeyConfigured("custom"); err != nil || !configured {
		t.Fatalf("key not configured: %v %v", configured, err)
	}
	// A failing validation must roll back the credential side effect.
	bad := "https://example.com/v1?secret=1"
	newKey := "other-key"
	if _, err := svc.UpdateProvider("custom", ProviderUpdate{BaseURL: &bad, APIKey: &newKey}); err == nil {
		t.Fatal("invalid base URL accepted")
	}
	if got, _ := keys.GetProviderKey("custom"); got != key {
		t.Fatalf("failed transaction did not restore key: %q", got)
	}
	if info, _ := svc.GetProvider("custom"); info.BaseURL != "https://example.com/v1" {
		t.Fatalf("failed transaction changed provider: %+v", info)
	}
	low := "low"
	params := core.DefaultModelParameters()
	params.ReasoningEffort = low
	params.Temperature = nil
	model, err := svc.AddModel(ModelInput{ProviderID: "custom", ModelID: "m1", Name: "M1", Parameters: &params})
	if err != nil || model.ID != "custom/m1" {
		t.Fatalf("add model: %+v %v", model, err)
	}
	current, err := svc.Current()
	if err != nil || current.Provider.ID != "custom" || current.Model.ID != "custom/m1" || !current.APIKeyConfigured {
		t.Fatalf("new model was not selected: %+v %v", current, err)
	}
	zero := 0.0
	updated, err := svc.UpdateModel("custom/m1", ModelUpdate{Name: ptrString("Renamed"), Parameters: &core.ModelParameters{ReasoningEffort: "default", TokenLimitField: "max_tokens", Temperature: &zero}})
	if err != nil || updated.Name != "Renamed" || updated.Temperature == nil || *updated.Temperature != 0 {
		t.Fatalf("update model: %+v %v", updated, err)
	}
	if _, err := svc.SetConfigField("timeout_seconds", "120"); err != nil {
		t.Fatal(err)
	}
	if value, err := GetConfigField(mustConfig(t, svc), "timeout_seconds"); err != nil || value != 120 {
		t.Fatalf("config field did not persist: %v %v", value, err)
	}
	if _, err := svc.UseProvider("deepseek"); err != nil {
		t.Fatal(err)
	}
	if current, _ := svc.Current(); current.Provider.ID != "deepseek" {
		t.Fatalf("provider use failed: %+v", current)
	}
	if _, err := svc.UpdateProvider("custom", ProviderUpdate{APIKey: ptrString("")}); err != nil {
		t.Fatal(err)
	}
	if configured, _ := svc.ProviderKeyConfigured("custom"); configured {
		t.Fatal("empty key did not clear credential")
	}
	_ = keys.SetProviderKey("custom", "again")
	if err := svc.RemoveProvider("custom"); err != nil {
		t.Fatal(err)
	}
	if _, err := keys.GetProviderKey("custom"); !errors.Is(err, credentials.ErrNotFound) {
		t.Fatalf("removed provider kept credential: %v", err)
	}
}

func ptrString(value string) *string { return &value }

func mustConfig(t *testing.T, svc *Service) core.Config {
	t.Helper()
	cfg, err := svc.Config()
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func TestLastProviderRemovalFailsAndRollsBack(t *testing.T) {
	svc, keys := newTestService(t, "http://127.0.0.1:1")
	if err := svc.RemoveProvider("deepseek"); err == nil {
		t.Fatal("removed the only provider")
	}
	if got, _ := keys.GetProviderKey("deepseek"); got != "test-key" {
		t.Fatalf("failed removal deleted credential: %q", got)
	}
	cfg := mustConfig(t, svc)
	if len(cfg.Providers) != 1 || len(cfg.Models) != 2 {
		t.Fatalf("failed removal changed config: %+v", cfg)
	}
	if err := svc.RemoveModel("deepseek/deepseek-flash"); err != nil {
		t.Fatal(err)
	}
	if err := svc.RemoveModel("deepseek/deepseek-v4-pro"); err == nil {
		t.Fatal("removed the last model")
	}
}

func TestConcurrentProviderUpdatesDoNotLoseChanges(t *testing.T) {
	dir := t.TempDir()
	const workers = 8
	var wg sync.WaitGroup
	errs := make(chan error, workers)
	for i := 0; i < workers; i++ {
		i := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			svc, err := Open(dir)
			if err != nil {
				errs <- err
				return
			}
			svc.Keys = &memoryKeys{}
			id := fmt.Sprintf("p%d", i)
			if _, err := svc.AddProvider(ProviderInput{ID: id, Name: id, BaseURL: "https://example.com/v1"}); err != nil {
				errs <- err
				return
			}
			if _, err := svc.AddModel(ModelInput{ProviderID: id, ModelID: "m", Name: id}); err != nil {
				errs <- err
			}
			if _, err := svc.SetConfigField("timeout_seconds", fmt.Sprint(30+i)); err != nil {
				errs <- err
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	svc, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := svc.Config()
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < workers; i++ {
		id := fmt.Sprintf("p%d", i)
		if _, ok := cfg.FindProvider(id); !ok {
			t.Fatalf("lost provider %s in concurrent update: %+v", id, cfg.Providers)
		}
		if _, ok := cfg.FindModel(id + "/m"); !ok {
			t.Fatalf("lost model %s/m in concurrent update", id)
		}
	}
	if cfg.TimeoutSeconds < 30 || cfg.TimeoutSeconds > 30+workers-1 {
		t.Fatalf("unexpected timeout value: %d", cfg.TimeoutSeconds)
	}
}

func TestTranslateSentenceDictionaryImageAndSave(t *testing.T) {
	server := sseTextServer(t, []string{"这是", "句子。"})
	defer server.Close()
	svc, _ := newTestService(t, server.URL)
	result, err := svc.Translate(context.Background(), TranslateRequest{Text: "This is a sentence.", Mode: "auto", Source: "test"})
	if err != nil {
		t.Fatal(err)
	}
	if result.Mode != "sentence" || result.Text != "这是句子。" || result.TargetLanguage != "简体中文" {
		t.Fatalf("unexpected sentence result: %+v", result)
	}
	if result.Provider.ID != "deepseek" || result.Model.ID != "deepseek/deepseek-flash" {
		t.Fatalf("unexpected model refs: %+v", result)
	}

	dictDoc := `{"senses":[{"part_of_speech":"n.","meaning":"银行","in_context":false}],"source_language":"en","lemma":"bank","pronunciation":"/bæŋk/"}`
	dictServer := sseTextServer(t, []string{dictDoc})
	defer dictServer.Close()
	svc2, _ := newTestService(t, dictServer.URL)
	saved, err := svc2.Translate(context.Background(), TranslateRequest{
		Text: "banks", Context: "I went to the banks.", Mode: "word", Save: true, Note: "finance", Source: "test",
	})
	if err != nil {
		t.Fatal(err)
	}
	if saved.Dictionary == nil || saved.Dictionary.Lemma != "bank" || !saved.Saved || saved.VocabularyEntryID == "" {
		t.Fatalf("dictionary result was not saved: %+v", saved)
	}
	entries, err := svc2.Vocabulary()
	if err != nil || len(entries) != 1 || entries[0].Note != "finance" || entries[0].Kind != "word" || entries[0].Context != "I went to the banks." {
		t.Fatalf("unexpected vocabulary: %+v %v", entries, err)
	}

	var captured map[string]any
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	imageServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&captured)
		w.Header().Set("Content-Type", "text/event-stream")
		content, _ := json.Marshal("<source>Hello</source><translation>你好</translation>")
		fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%s},\"index\":0}]}\n\n", content)
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{},\"finish_reason\":\"stop\",\"index\":0}]}\n\ndata: [DONE]\n\n")
	}))
	defer imageServer.Close()
	svc3, _ := newTestService(t, imageServer.URL)
	imgResult, err := svc3.Translate(context.Background(), TranslateRequest{Images: [][]byte{buf.Bytes()}, Target: "简体中文", Source: "test"})
	if err != nil {
		t.Fatal(err)
	}
	if imgResult.Mode != "image" || imgResult.RecognizedText != "Hello" || imgResult.Text != "你好" || imgResult.TargetLanguage != "简体中文" {
		t.Fatalf("unexpected image result: %+v", imgResult)
	}
	imgAuto, err := svc3.Translate(context.Background(), TranslateRequest{Images: [][]byte{buf.Bytes()}, Target: "auto", Source: "test"})
	if err != nil || imgAuto.TargetLanguage != "简体中文" {
		t.Fatalf("image auto target not normalized: %+v %v", imgAuto, err)
	}
	msgs, _ := captured["messages"].([]any)
	parts, _ := msgs[1].(map[string]any)["content"].([]any)
	if len(parts) != 2 || !strings.HasPrefix(parts[1].(map[string]any)["image_url"].(map[string]any)["url"].(string), "data:image/png;base64,") {
		t.Fatalf("image payload was not sent correctly: %v", parts)
	}

	if err := svc3.PrepareTranslate(nil, TranslateRequest{}); err == nil {
		t.Fatal("empty request accepted")
	}
	noVision := false
	if _, err := svc3.AddModel(ModelInput{ProviderID: "deepseek", ModelID: "text-only", Name: "Text only", Vision: &noVision}); err != nil {
		t.Fatal(err)
	}
	cfg := mustConfig(t, svc3)
	if err := svc3.PrepareTranslate(&cfg, TranslateRequest{Images: [][]byte{buf.Bytes()}}); err == nil {
		t.Fatal("image accepted by a non-vision model")
	}
}

func TestTranslateRequestImageLimitsAreValidatedBeforeUse(t *testing.T) {
	tooMany := make([][]byte, MaxInputImages+1)
	if err := ValidateTranslateRequest(TranslateRequest{Images: tooMany}); err == nil {
		t.Fatal("too many images were accepted")
	}
	if err := ValidateTranslateRequest(TranslateRequest{ContextImage: []byte{1}}); err == nil {
		t.Fatal("context image without input images was accepted")
	}
}

func TestServiceTrimsLookupIDs(t *testing.T) {
	svc, _ := newTestService(t, "http://127.0.0.1:1")
	models, err := svc.ListModels("  ")
	if err != nil || len(models) == 0 {
		t.Fatalf("blank provider filter should list all models: %+v %v", models, err)
	}
	models, err = svc.ListModels(" deepseek ")
	if err != nil || len(models) == 0 {
		t.Fatalf("padded provider filter failed: %+v %v", models, err)
	}
	if _, err := svc.GetProvider(" deepseek "); err != nil {
		t.Fatalf("padded provider lookup failed: %v", err)
	}
	if _, err := svc.GetModel(" deepseek/deepseek-flash "); err != nil {
		t.Fatalf("padded model lookup failed: %v", err)
	}
	if ok, err := svc.ProviderKeyConfigured(" deepseek "); err != nil || !ok {
		t.Fatalf("padded provider key status failed: %v %v", ok, err)
	}
	cfg := mustConfig(t, svc)
	if err := svc.PrepareTranslate(&cfg, TranslateRequest{Text: "hello", ModelID: " deepseek/deepseek-v4-pro ", Demo: true}); err != nil {
		t.Fatalf("padded model override failed: %v", err)
	}
}

type failingReadKeys struct {
	memoryKeys
	setCalls int
}

func (k *failingReadKeys) GetProviderKey(string) (string, error) {
	return "", errors.New("credential manager unavailable")
}

func (k *failingReadKeys) SetProviderKey(providerID, key string) error {
	k.setCalls++
	return k.memoryKeys.SetProviderKey(providerID, key)
}

func TestProviderKeyWriteAbortsWhenOldKeyUnreadable(t *testing.T) {
	svc, _ := newTestService(t, "http://127.0.0.1:1")
	keys := &failingReadKeys{memoryKeys: memoryKeys{values: map[string]string{}}}
	svc.Keys = keys
	cfgBefore, err := svc.Config()
	if err != nil {
		t.Fatal(err)
	}
	key := "new-key"
	if _, err := svc.AddProvider(ProviderInput{ID: "other", Name: "Other", BaseURL: "https://example.com/v1", APIKey: &key}); err == nil {
		t.Fatal("provider add succeeded despite unreadable credential store")
	}
	if keys.setCalls != 0 {
		t.Fatalf("key was written after failed read: %d", keys.setCalls)
	}
	cfgAfter, err := svc.Config()
	if err != nil {
		t.Fatal(err)
	}
	if len(cfgAfter.Providers) != len(cfgBefore.Providers) {
		t.Fatalf("configuration changed after failed key read: %+v", cfgAfter.Providers)
	}
	if err := svc.RemoveProvider("deepseek"); err == nil {
		t.Fatal("provider removal proceeded despite unreadable credential store")
	}
}

func TestDemoTranslationNeedsNoKey(t *testing.T) {
	svc, _ := newTestService(t, "http://127.0.0.1:1")
	_ = svc.Keys.DeleteProviderKey("deepseek")
	result, err := svc.Translate(context.Background(), TranslateRequest{Text: "bank", Mode: "word", Demo: true})
	if err != nil || result.Dictionary == nil || !result.Demo {
		t.Fatalf("demo translation failed: %+v %v", result, err)
	}
}

func TestJobLifecycleCancelStaleAndPrune(t *testing.T) {
	server := sseTextServer(t, []string{"ok"})
	defer server.Close()
	svc, _ := newTestService(t, server.URL)
	cfg := mustConfig(t, svc)
	req := TranslateRequest{Text: "This is a sentence.", Mode: "auto", Source: "job-test"}
	job, err := svc.CreateJob(JobRequest{Translate: req, Config: &cfg})
	if err != nil {
		t.Fatal(err)
	}
	final, err := svc.ExecuteJob(context.Background(), job.ID, os.Getpid())
	if err != nil || final.Status != JobSucceeded || final.Result == nil || final.Result.Text != "ok" {
		t.Fatalf("job execution failed: %+v %v", final, err)
	}
	if final.WorkerPID != 0 || final.WorkerCreatedAt != nil {
		t.Fatalf("finished job retained worker process metadata: %+v", final)
	}
	if _, _, err := svc.CancelJob(job.ID); err == nil {
		t.Fatal("cancel succeeded for finished job")
	}

	cancelJob, err := svc.CreateJob(JobRequest{Translate: req, Config: &cfg})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok, err := svc.StartJob(cancelJob.ID, 0); err != nil || !ok {
		t.Fatalf("start job: %v %v", ok, err)
	}
	cancelled, killed, err := svc.CancelJob(cancelJob.ID)
	if err != nil || cancelled.Status != JobCancelled || killed {
		t.Fatalf("cancel job: %+v %v %v", cancelled, killed, err)
	}
	if _, err := svc.FinishJob(cancelJob.ID, &TranslateResult{Text: "late"}, nil); err != nil {
		t.Fatal(err)
	}
	after, err := svc.GetJob(cancelJob.ID)
	if err != nil || after.Status != JobCancelled || after.Result != nil {
		t.Fatalf("cancelled job was overwritten: %+v %v", after, err)
	}

	staleJob, err := svc.CreateJob(JobRequest{Translate: req, Config: &cfg})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok, err := svc.StartJob(staleJob.ID, 999999); err != nil || !ok {
		t.Fatalf("start stale job: %v %v", ok, err)
	}
	path, _ := svc.jobPath(staleJob.ID)
	record, err := readJobFile(path)
	if err != nil {
		t.Fatal(err)
	}
	old := time.Now().UTC().Add(-time.Hour)
	record.StartedAt = &old
	record.WorkerPID = 999999
	if err := svc.writeJobFile(path, record); err != nil {
		t.Fatal(err)
	}
	reconciled, err := svc.GetJob(staleJob.ID)
	if err != nil || reconciled.Status != JobFailed || reconciled.Error == "" {
		t.Fatalf("stale job was not reconciled: %+v %v", reconciled, err)
	}

	queued, err := svc.CreateJob(JobRequest{Translate: req, Config: &cfg})
	if err != nil {
		t.Fatal(err)
	}
	removed, err := svc.PruneJobs(0)
	if err != nil || removed < 2 {
		t.Fatalf("prune removed %d jobs, err=%v", removed, err)
	}
	if _, err := svc.GetJob(queued.ID); err != nil {
		t.Fatalf("prune removed a queued job: %v", err)
	}
}

func TestCancelJobRespectsProcessIdentity(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("process creation time identity is Windows-only")
	}
	svc, _ := newTestService(t, "http://127.0.0.1:1")
	cfg := mustConfig(t, svc)
	req := TranslateRequest{Text: "This is a sentence.", Mode: "auto"}
	job, err := svc.CreateJob(JobRequest{Translate: req, Config: &cfg})
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("ping", "-n", "30", "127.0.0.1")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	waited := make(chan error, 1)
	go func() { waited <- cmd.Wait() }()
	defer func() {
		_ = cmd.Process.Kill()
	}()
	if _, ok, err := svc.StartJob(job.ID, cmd.Process.Pid); err != nil || !ok {
		t.Fatalf("start job: %v %v", ok, err)
	}
	path, _ := svc.jobPath(job.ID)
	record, err := readJobFile(path)
	if err != nil {
		t.Fatal(err)
	}
	old := time.Unix(1, 0).UTC()
	record.WorkerCreatedAt = &old
	if err := svc.writeJobFile(path, record); err != nil {
		t.Fatal(err)
	}
	cancelled, killed, err := svc.CancelJob(job.ID)
	if err != nil || cancelled.Status != JobCancelled || killed {
		t.Fatalf("mismatched process identity was terminated: %+v killed=%v err=%v", cancelled, killed, err)
	}
	if !processExistsForTest(cmd.Process.Pid) {
		t.Fatal("unrelated process was killed despite mismatched creation time")
	}
	_ = cmd.Process.Kill()
	select {
	case <-waited:
	case <-time.After(5 * time.Second):
		t.Fatal("test child did not exit")
	}
}

func TestQueuedTimeoutTerminatesHungWorker(t *testing.T) {
	svc, _ := newTestService(t, "http://127.0.0.1:1")
	cfg := mustConfig(t, svc)
	req := TranslateRequest{Text: "This is a sentence.", Mode: "auto"}
	job, err := svc.CreateJob(JobRequest{Translate: req, Config: &cfg})
	if err != nil {
		t.Fatal(err)
	}
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("ping", "-n", "30", "127.0.0.1")
	} else {
		cmd = exec.Command("sleep", "30")
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	waited := make(chan error, 1)
	go func() { waited <- cmd.Wait() }()
	defer func() {
		_ = cmd.Process.Kill()
	}()
	if _, err := svc.RecordWorkerPID(job.ID, cmd.Process.Pid); err != nil {
		t.Fatal(err)
	}
	path, _ := svc.jobPath(job.ID)
	record, err := readJobFile(path)
	if err != nil {
		t.Fatal(err)
	}
	old := time.Now().UTC().Add(-2 * time.Minute)
	record.CreatedAt = old
	record.UpdatedAt = old
	if err := svc.writeJobFile(path, record); err != nil {
		t.Fatal(err)
	}
	reconciled, err := svc.GetJob(job.ID)
	if err != nil || reconciled.Status != JobFailed || reconciled.WorkerPID != 0 {
		t.Fatalf("queued timeout was not reconciled: %+v %v", reconciled, err)
	}
	select {
	case <-waited:
	case <-time.After(5 * time.Second):
		t.Fatal("hung queued worker was not terminated")
	}
}

func TestCancelJobTerminatesWorkerProcess(t *testing.T) {
	svc, _ := newTestService(t, "http://127.0.0.1:1")
	cfg := mustConfig(t, svc)
	req := TranslateRequest{Text: "This is a sentence.", Mode: "auto"}
	job, err := svc.CreateJob(JobRequest{Translate: req, Config: &cfg})
	if err != nil {
		t.Fatal(err)
	}
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("ping", "-n", "30", "127.0.0.1")
	} else {
		cmd = exec.Command("sleep", "30")
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	waited := make(chan error, 1)
	go func() { waited <- cmd.Wait() }()
	defer func() {
		_ = cmd.Process.Kill()
	}()
	if _, ok, err := svc.StartJob(job.ID, cmd.Process.Pid); err != nil || !ok {
		t.Fatalf("start job: %v %v", ok, err)
	}
	cancelled, killed, err := svc.CancelJob(job.ID)
	if err != nil || cancelled.Status != JobCancelled || !killed {
		t.Fatalf("cancel did not terminate worker: %+v killed=%v err=%v", cancelled, killed, err)
	}
	select {
	case <-waited:
	case <-time.After(5 * time.Second):
		t.Fatal("worker process was not terminated")
	}
}

func TestListJobsSkipsInvalidJobFilesAndPruneUpdatesTimestamp(t *testing.T) {
	server := sseTextServer(t, []string{"ok"})
	defer server.Close()
	svc, _ := newTestService(t, server.URL)
	cfg := mustConfig(t, svc)
	req := TranslateRequest{Text: "This is a sentence.", Mode: "auto"}
	job, err := svc.CreateJob(JobRequest{Translate: req, Config: &cfg})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ExecuteJob(context.Background(), job.ID, 0); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(svc.jobsDir(), "notes.json"), []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	jobs, err := svc.ListJobs()
	if err != nil || len(jobs) != 1 || jobs[0].ID != job.ID {
		t.Fatalf("list with stray file failed: %+v %v", jobs, err)
	}
	stale, err := svc.CreateJob(JobRequest{Translate: req, Config: &cfg})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok, err := svc.StartJob(stale.ID, 999999); err != nil || !ok {
		t.Fatalf("start stale job: %v %v", ok, err)
	}
	path, _ := svc.jobPath(stale.ID)
	record, err := readJobFile(path)
	if err != nil {
		t.Fatal(err)
	}
	old := time.Now().UTC().Add(-time.Hour)
	record.StartedAt = &old
	record.WorkerPID = 999999
	record.UpdatedAt = old
	if err := svc.writeJobFile(path, record); err != nil {
		t.Fatal(err)
	}
	before := time.Now().UTC()
	removed, err := svc.PruneJobs(24 * time.Hour)
	if err != nil || removed != 0 {
		t.Fatalf("prune with timeout reconcile: removed %d err=%v", removed, err)
	}
	reconciled, err := readJobFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if reconciled.Status != JobFailed || reconciled.UpdatedAt.Before(before) {
		t.Fatalf("prune reconcile did not update timestamp: %+v", reconciled)
	}
}
