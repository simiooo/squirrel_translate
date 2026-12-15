package llm

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/simiooo/squirrel_translate/internal/core"
)

func TestVisionStreamSendsMultimodalImagePayload(t *testing.T) {
	pngSample := []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a, 1, 2, 3, 4}
	wantDataURL := "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngSample)

	for _, target := range []string{"自动", "日本語"} {
		t.Run(target, func(t *testing.T) {
			var captured map[string]any
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
					t.Error(err)
				}
				w.Header().Set("Content-Type", "text/event-stream")
				sse(w, map[string]string{"reasoning_content": "reading screenshot"}, "")
				sse(w, map[string]string{"content": "译文结果"}, "")
				sse(w, map[string]string{}, "stop")
				fmt.Fprint(w, "data: [DONE]\n\n")
			}))
			defer server.Close()

			cfg := testConfig(server.URL)
			var gotText, gotThought string
			err := Stream(context.Background(), Request{
				Selection: core.Selection{ImagePNG: pngSample, Locale: "zh-CN", Bounds: core.Rect{Width: 120, Height: 60}},
				Mode:      "image",
				Target:    target,
				Config:    cfg,
				Key:       "test-vision-key",
			}, func(e Event) {
				if e.Kind == "text" {
					gotText += e.Text
				}
				if e.Kind == "reasoning" {
					gotThought += e.Text
				}
			})
			if err != nil {
				t.Fatal(err)
			}
			if gotText != "译文结果" || gotThought != "reading screenshot" {
				t.Fatalf("unexpected stream output: text=%q thought=%q", gotText, gotThought)
			}
			msgs, _ := captured["messages"].([]any)
			if len(msgs) != 2 {
				t.Fatalf("expected 2 messages, got %d", len(msgs))
			}
			sysMsg := msgs[0].(map[string]any)["content"].(string)
			userParts := msgs[1].(map[string]any)["content"].([]any)
			if len(userParts) != 2 {
				t.Fatalf("expected 2 multimodal parts, got %d", len(userParts))
			}
			textPart := userParts[0].(map[string]any)["text"].(string)
			imgPart := userParts[1].(map[string]any)["image_url"].(map[string]any)["url"].(string)
			if imgPart != wantDataURL {
				t.Fatalf("unexpected image data url: %q", imgPart)
			}
			if target == "自动" {
				if !strings.Contains(sysMsg, "secondary_language") || !strings.Contains(textPart, `"secondary_language":"English"`) {
					t.Fatalf("auto image target missing primary/secondary language guidance: sys=%q text=%q", sysMsg, textPart)
				}
			} else {
				if !strings.Contains(textPart, `"target_language":"日本語"`) {
					t.Fatalf("explicit image target missing target_language: %q", textPart)
				}
			}
		})
	}
}

func TestVisionStreamSendsContextImageAndTaggedSource(t *testing.T) {
	selected := []byte("selected")
	contextImage := []byte("context")
	var captured map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Error(err)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		for _, chunk := range []string{
			"<source>\n第一行\n第",
			"二行\n</sour",
			"ce>\n<trans",
			"lation>\n译文 **粗体**",
			"</trans",
			"lation>",
		} {
			sse(w, map[string]string{"content": chunk}, "")
		}
		sse(w, map[string]string{}, "stop")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer server.Close()

	var source, text string
	err := Stream(context.Background(), Request{
		Selection: core.Selection{ImagePNG: selected, ContextImagePNG: contextImage, Locale: "zh-CN"},
		Mode:      "image",
		Target:    "简体中文",
		Config:    testConfig(server.URL),
		Key:       "test-vision-key",
	}, func(e Event) {
		switch e.Kind {
		case "source":
			source += e.Text
		case "text":
			text += e.Text
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if source != "第一行\n第二行" || text != "译文 **粗体**" {
		t.Fatalf("unexpected tagged result: source=%q text=%q", source, text)
	}
	msgs := captured["messages"].([]any)
	system := msgs[0].(map[string]any)["content"].(string)
	userParts := msgs[1].(map[string]any)["content"].([]any)
	if len(userParts) != 3 {
		t.Fatalf("expected text plus two images, got %d parts", len(userParts))
	}
	firstImage := userParts[1].(map[string]any)["image_url"].(map[string]any)["url"].(string)
	secondImage := userParts[2].(map[string]any)["image_url"].(map[string]any)["url"].(string)
	if firstImage != "data:image/png;base64,"+base64.StdEncoding.EncodeToString(selected) ||
		secondImage != "data:image/png;base64,"+base64.StdEncoding.EncodeToString(contextImage) {
		t.Fatalf("selected and context images were sent in the wrong order: %q then %q", firstImage, secondImage)
	}
	textPayload := userParts[0].(map[string]any)["text"].(string)
	if !strings.Contains(system, "Image 1 is the selected image") ||
		!strings.Contains(system, "image 2 is an expanded context view") ||
		!strings.Contains(system, "<source>") ||
		!strings.Contains(textPayload, `"context_image"`) {
		t.Fatalf("prompt does not distinguish selected and context images: system=%q payload=%q", system, textPayload)
	}
}

func TestVisionStreamSendsMultipleInputImagesInOrder(t *testing.T) {
	first := []byte("first image")
	second := []byte("second image")
	var captured map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Error(err)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		sse(w, map[string]string{"content": "<source>one</source><translation>一</translation>"}, "")
		sse(w, map[string]string{}, "stop")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer server.Close()

	err := Stream(context.Background(), Request{
		Selection: core.Selection{Images: [][]byte{first, second}, Locale: "en-US"},
		Mode:      "image",
		Target:    "简体中文",
		Config:    testConfig(server.URL),
		Key:       "test-vision-key",
	}, func(Event) {})
	if err != nil {
		t.Fatal(err)
	}
	msgs := captured["messages"].([]any)
	system := msgs[0].(map[string]any)["content"].(string)
	userParts := msgs[1].(map[string]any)["content"].([]any)
	if len(userParts) != 3 {
		t.Fatalf("expected text plus two selected images, got %d parts", len(userParts))
	}
	firstURL := userParts[1].(map[string]any)["image_url"].(map[string]any)["url"].(string)
	secondURL := userParts[2].(map[string]any)["image_url"].(map[string]any)["url"].(string)
	if firstURL != "data:image/png;base64,"+base64.StdEncoding.EncodeToString(first) ||
		secondURL != "data:image/png;base64,"+base64.StdEncoding.EncodeToString(second) {
		t.Fatalf("selected images were sent in the wrong order: %q then %q", firstURL, secondURL)
	}
	if !strings.Contains(system, "Images 1-2 are the selected images") ||
		!strings.Contains(system, "<source>") {
		t.Fatalf("prompt does not describe the selected image list: %q", system)
	}
}

func TestClassifyImageOutputRecognizesSourceTags(t *testing.T) {
	for _, input := range []string{"<source>", "  \uFEFF<SOURCE>\n"} {
		kind, _, decided := classifyImageOutput([]byte(input))
		if !decided || kind != imageOutputSource {
			t.Fatalf("classify %q = kind=%v decided=%v", input, kind, decided)
		}
	}
	for _, prefix := range []string{"<s", "<sou", "<sourc", "<SOURCE"} {
		if kind, _, decided := classifyImageOutput([]byte(prefix)); decided {
			t.Fatalf("partial source prefix %q decided too early as %v", prefix, kind)
		}
	}
	if kind, payload, decided := classifyImageOutput([]byte("<source>\nhello")); !decided || kind != imageOutputSource || string(payload) != "\nhello" {
		t.Fatalf("source payload lost: kind=%v payload=%q decided=%v", kind, payload, decided)
	}
	if kind, _, decided := classifyImageOutput([]byte("<table>not our tag")); !decided || kind != imageOutputText {
		t.Fatalf("ordinary HTML was misclassified as a source block: kind=%v decided=%v", kind, decided)
	}
}

func TestVisionWordScreenshotStreamsCompactDictionary(t *testing.T) {
	var prompt string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Messages []struct{ Content json.RawMessage }
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		if len(body.Messages) > 0 {
			if err := json.Unmarshal(body.Messages[0].Content, &prompt); err != nil {
				t.Error(err)
			}
		}
		w.Header().Set("Content-Type", "text/event-stream")
		sse(w, map[string]string{"content": "\uFEFF  \n" + `{"word":"banks","senses":[{"part_of_speech":"n.","meaning":"银行","in_context":false}`}, "")
		sse(w, map[string]string{"content": `],"source_language":"en","lemma":"bank","pronunciation":"/bæŋks/"}`}, "")
		sse(w, map[string]string{}, "stop")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer server.Close()

	cfg := testConfig(server.URL)
	var snapshots []core.Dictionary
	var kinds []string
	err := Stream(context.Background(), Request{
		Selection: core.Selection{ImagePNG: []byte{1, 2, 3}, Locale: "zh-CN"},
		Mode:      "image",
		Target:    "简体中文",
		Config:    cfg,
		Key:       "test-vision-key",
	}, func(e Event) {
		kinds = append(kinds, e.Kind)
		if e.Dictionary != nil {
			snapshots = append(snapshots, *e.Dictionary)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(prompt, "single word or short phrase") || !strings.Contains(prompt, "word, senses, source_language, lemma, pronunciation") {
		t.Fatalf("vision prompt does not request compact dictionary output: %q", prompt)
	}
	if strings.Join(kinds, ",") != "answer_start,dictionary,dictionary" {
		t.Fatalf("word screenshot took the text path or lost streaming: %v", kinds)
	}
	if len(snapshots) != 2 || snapshots[0].Word != "banks" || snapshots[0].Lemma != "" || snapshots[0].Senses[0].Meaning != "银行" {
		t.Fatalf("first screenshot sense waited for metadata or lost the recognized word: %+v", snapshots)
	}
	final := snapshots[len(snapshots)-1]
	if err := core.Validate.Struct(final); err != nil || final.Lemma != "bank" || final.SourceLanguage != "en" || final.Pronunciation != "/bæŋks/" {
		t.Fatalf("screenshot dictionary cannot be collected: %+v %v", final, err)
	}
}

func TestClassifyImageOutputHandlesFencedJSON(t *testing.T) {
	for _, input := range []string{"```json\n{", "```JSON\r\n  {", "```\n{", "\uFEFF ```json\n{"} {
		kind, payload, decided := classifyImageOutput([]byte(input))
		if !decided || kind != imageOutputFencedDictionary || string(payload) != "{" {
			t.Fatalf("classify %q = kind=%v payload=%q decided=%v", input, kind, payload, decided)
		}
	}
	if kind, _, decided := classifyImageOutput([]byte("```go\nfmt.Println()")); !decided || kind != imageOutputText {
		t.Fatalf("non-JSON code fence must remain text: kind=%v decided=%v", kind, decided)
	}
}

func TestVisionFencedWordScreenshotUsesDictionaryRenderer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		sse(w, map[string]string{"content": "```js"}, "")
		sse(w, map[string]string{"content": "on\r\n  "}, "")
		sse(w, map[string]string{"content": `{"word":"melody.","senses":[{"part_of_speech":"noun","meaning":"旋律","in_context":false}`}, "")
		sse(w, map[string]string{"content": `],"source_language":"en","lemma":"melody","pronunciation":"/ˈmel.ə.di/"}`}, "")
		sse(w, map[string]string{"content": "\n```"}, "")
		sse(w, map[string]string{}, "stop")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer server.Close()

	cfg := testConfig(server.URL)
	var snapshots []core.Dictionary
	var kinds []string
	var texts []string
	err := Stream(context.Background(), Request{
		Selection: core.Selection{ImagePNG: []byte{1, 2, 3}, Locale: "zh-CN"},
		Mode:      "image",
		Target:    "简体中文",
		Config:    cfg,
		Key:       "test-vision-key",
	}, func(e Event) {
		kinds = append(kinds, e.Kind)
		if e.Kind == "text" {
			texts = append(texts, e.Text)
		}
		if e.Dictionary != nil {
			snapshots = append(snapshots, *e.Dictionary)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(kinds, ",") != "answer_start,dictionary,dictionary" || len(snapshots) != 2 {
		t.Fatalf("fenced JSON leaked into the text renderer: kinds=%v texts=%q snapshots=%+v", kinds, texts, snapshots)
	}
	final := snapshots[len(snapshots)-1]
	if final.Word != "melody." || final.Lemma != "melody" || final.Senses[0].Meaning != "旋律" || final.Pronunciation != "/ˈmel.ə.di/" {
		t.Fatalf("fenced screenshot dictionary was not decoded: %+v", final)
	}
}

func TestVisionDictionaryRequiresRecognizedWord(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		sse(w, map[string]string{"content": `{"senses":[{"part_of_speech":"n.","meaning":"银行","in_context":false}],"source_language":"en","lemma":"bank"}`}, "")
		sse(w, map[string]string{}, "stop")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer server.Close()
	cfg := testConfig(server.URL)
	if err := Stream(context.Background(), Request{Selection: core.Selection{ImagePNG: []byte{1}}, Mode: "image", Target: "简体中文", Config: cfg, Key: "test-vision-key"}, func(Event) {}); err == nil {
		t.Fatal("screenshot dictionary without a recognized word was accepted")
	}
}

func TestVisionDemoModeStreamsAndHonorsCancel(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var text string
	err := Stream(ctx, Request{
		Selection: core.Selection{ImagePNG: []byte{1, 2, 3}, Bounds: core.Rect{Width: 320, Height: 180}},
		Mode:      "image",
		Target:    "自动",
		Config:    core.DefaultConfig(),
		Demo:      true,
	}, func(e Event) {
		if e.Kind == "text" {
			text += e.Text
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, "320 × 180") {
		t.Fatalf("demo image output missing dimensions: %q", text)
	}
}

func TestVisionRequiresVisionCapableModel(t *testing.T) {
	cfg := core.DefaultConfig()
	activeModel(&cfg).Vision = false
	err := Stream(context.Background(), Request{
		Selection: core.Selection{ImagePNG: []byte{1, 2, 3}},
		Mode:      "image",
		Target:    "简体中文",
		Config:    cfg,
		Key:       "test-vision-key",
	}, func(Event) {})
	if err == nil || !strings.Contains(err.Error(), "图片输入") {
		t.Fatalf("image request reached a model without image support: %v", err)
	}
}
