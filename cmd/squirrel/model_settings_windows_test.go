//go:build windows

package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/simiooo/squirrel_translate/internal/core"
	"github.com/simiooo/squirrel_translate/internal/modelsdev"
)

func modelSettingsTestApp(cfg core.Config) *application {
	return &application{
		cfg: cfg, draft: cfg.Clone(), tab: 3, settingsTab: 0,
		mode: "自动", target: "自动", timeoutDraft: "90",
		keys: map[string]string{}, keyDrafts: map[string]*string{},
	}
}

func hoverSettingsLabel(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	rect, ok := tt.Find(label)
	if !ok {
		t.Fatalf("cannot hover missing %q", label)
	}
	tt.MoveTo(ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2})
	tt.Frame()
}

func TestModelSettingsDeletionRequiresPopconfirm(t *testing.T) {
	a := modelSettingsTestApp(core.DefaultConfig())
	a.showModelOverview()
	tt := ui.NewTester(a.view, 1040, 704)
	hoverSettingsLabel(t, tt, "DeepSeek Flash")
	if err := tt.Click("删除模型：DeepSeek Flash"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.Find("删除模型？"); !ok {
		t.Fatal("model delete did not open a confirmation")
	}
	if len(a.draft.Models) != 2 {
		t.Fatal("model was deleted before confirmation")
	}
	if err := tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.Find("删除模型？"); ok {
		t.Fatal("cancel did not dismiss the model confirmation")
	}
	if len(a.draft.Models) != 2 {
		t.Fatal("cancel changed the model list")
	}
	hoverSettingsLabel(t, tt, "DeepSeek Flash")
	if err := tt.Click("删除模型：DeepSeek Flash"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("删除"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(a.draft.Models) != 1 || a.draft.CurrentModelID != "deepseek/deepseek-v4-pro" {
		t.Fatalf("confirmed model delete left models=%+v current=%q", a.draft.Models, a.draft.CurrentModelID)
	}
	hoverSettingsLabel(t, tt, "DeepSeek")
	if err := tt.Click("删除服务商：DeepSeek"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.Find("删除服务商？"); !ok {
		t.Fatal("provider delete did not open a confirmation")
	}
	if len(a.draft.Providers) != 1 {
		t.Fatal("provider was deleted before confirmation")
	}
	if err := tt.Click("删除"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(a.draft.Providers) != 0 || len(a.draft.Models) != 0 || a.draft.CurrentModelID != "" {
		t.Fatalf("provider delete left providers=%v models=%v current=%q", a.draft.Providers, a.draft.Models, a.draft.CurrentModelID)
	}
}

func TestModelSelectionInitializesFromAStaleReference(t *testing.T) {
	cfg := core.DefaultConfig()
	cfg.CurrentModelID = ""
	a := modelSettingsTestApp(cfg)
	tt := ui.NewTester(a.view, 1040, 704)
	if a.draft.CurrentModelID != cfg.Models[0].ID {
		t.Fatalf("empty current model was not initialized to %q: %q", cfg.Models[0].ID, a.draft.CurrentModelID)
	}
	if _, ok := tt.Find("切换服务商"); !ok {
		t.Fatal("initialized model page did not render the cascading selector")
	}
}

func TestModelSelectionEmptyStateCanAddARemoteProvider(t *testing.T) {
	a := modelSettingsTestApp(core.Config{TimeoutSeconds: 90, StructuredMode: "prompt"})
	tt := ui.NewTester(a.view, 1040, 704)
	if _, ok := tt.Find("还没有服务商"); !ok {
		t.Fatal("empty model page did not explain the state")
	}
	if err := tt.Click("添加服务商"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("OpenAI"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("完成"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	provider, model, err := a.draft.ActiveModel()
	if err != nil || provider.ID != "openai" || model.ModelID != "gpt-5.4" {
		t.Fatalf("adding the first provider did not initialize its first model: provider=%+v model=%+v err=%v", provider, model, err)
	}
}

func TestModelSettingsCanAddCustomProviderAndModel(t *testing.T) {
	a := modelSettingsTestApp(core.Config{TimeoutSeconds: 90, StructuredMode: "prompt"})
	tt := ui.NewTester(a.view, 1040, 704)
	if err := tt.Click("添加服务商"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("自定义服务商"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	a.providerForm.name = "Local"
	a.providerForm.baseURL = "https://example.test/v1"
	if err := tt.Click("完成"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(a.draft.Providers) != 1 || a.draft.Providers[0].Name != "Local" || len(a.draft.Models) != 0 {
		t.Fatalf("custom provider was not added: providers=%+v models=%+v", a.draft.Providers, a.draft.Models)
	}
	if _, ok := tt.Find("暂无模型"); !ok {
		t.Fatal("empty provider group did not explain that it has no models")
	}
	hoverSettingsLabel(t, tt, "Local")
	if err := tt.Click("添加模型：Local"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("自定义模型"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	a.modelForm.modelID = "local-model"
	a.modelForm.name = "Local Model"
	if !a.modelForm.vision {
		t.Fatal("new custom model did not default to image input enabled")
	}
	if err := tt.Click("完成"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	provider, model, err := a.draft.ActiveModel()
	if err != nil || provider.ID != "custom" || model.ModelID != "local-model" {
		t.Fatalf("custom model was not initialized as current: provider=%+v model=%+v err=%v", provider, model, err)
	}
}

func TestProviderAndModelUseSeparateForms(t *testing.T) {
	a := modelSettingsTestApp(core.DefaultConfig())
	a.showModelOverview()
	tt := ui.NewTester(a.view, 1040, 704)
	hoverSettingsLabel(t, tt, "DeepSeek")
	if err := tt.Click("编辑服务商：DeepSeek"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.modelPage != modelPageProviderForm {
		t.Fatal("provider edit did not open its own form page")
	}
	if _, ok := tt.Find("模型 ID"); ok {
		t.Fatal("provider form still exposes model configuration")
	}
	a.providerForm.name = "DeepSeek Team"
	if err := tt.Click("完成"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.draft.Providers[0].Name != "DeepSeek Team" || a.modelPage != modelPageProviders {
		t.Fatalf("provider form did not apply: %+v page=%v", a.draft.Providers[0], a.modelPage)
	}
	hoverSettingsLabel(t, tt, "DeepSeek Flash")
	if err := tt.Click("编辑模型：DeepSeek Flash"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.modelPage != modelPageModelForm {
		t.Fatal("model edit did not open its own form page")
	}
	if _, ok := tt.Find("服务商名称"); ok {
		t.Fatal("model form still exposes provider configuration")
	}
	a.modelForm.name = "Discarded"
	if err := tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.draft.Models[0].Name != "DeepSeek Flash" || a.modelPage != modelPageProviders {
		t.Fatalf("model cancel left %+v page=%v", a.draft.Models[0], a.modelPage)
	}
	hoverSettingsLabel(t, tt, "DeepSeek Flash")
	if err := tt.Click("编辑模型：DeepSeek Flash"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	a.modelForm.name = "Flash Renamed"
	a.modelForm.parameters.Temperature = "0.3"
	if err := tt.Click("完成"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	model := a.draft.Models[0]
	if model.Name != "Flash Renamed" || model.Temperature == nil || *model.Temperature != 0.3 {
		t.Fatalf("model form did not apply: %+v", model)
	}
}

func TestModelManagementHasBackNavigationAndTestAction(t *testing.T) {
	a := modelSettingsTestApp(core.DefaultConfig())
	a.showModelOverview()
	tt := ui.NewTester(a.view, 1040, 704)
	if _, ok := tt.Find("服务商与模型"); !ok {
		t.Fatal("provider manager heading is missing")
	}
	if _, ok := tt.Find("返回上一级"); !ok {
		t.Fatal("nested settings page has no back control")
	}
	if err := tt.Click("返回上一级"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.modelPage != modelPageSelect {
		t.Fatal("back did not return to model selection")
	}
	a.showModelOverview()
	tt.Frame()
	hoverSettingsLabel(t, tt, "DeepSeek Flash")
	if err := tt.Click("测试模型：DeepSeek Flash"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.status != tr("请先保存 API Key") {
		t.Fatalf("test action without a saved key reported %q", a.status)
	}
}

func TestModelAndProviderFormsStartMinimal(t *testing.T) {
	a := modelSettingsTestApp(core.DefaultConfig())
	a.showModelOverview()
	tt := ui.NewTester(a.view, 1040, 704)
	hoverSettingsLabel(t, tt, "DeepSeek")
	if err := tt.Click("编辑服务商：DeepSeek"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.providerForm.more {
		t.Fatal("provider form started with More expanded")
	}
	if _, ok := tt.Find("服务商 ID"); !ok {
		t.Fatal("provider form does not show the provider ID")
	}
	if _, ok := tt.Find("API 地址"); ok {
		t.Fatal("provider form shows the API endpoint before More")
	}
	if _, ok := tt.Find("API Key"); ok {
		t.Fatal("provider form shows the API key before More")
	}
	a.providerForm.more = true
	a.bump()
	tt.Frame()
	if _, ok := tt.Find("API 地址"); !ok {
		t.Fatal("provider More did not reveal the API endpoint")
	}

	a.showModelOverview()
	tt.Frame()
	hoverSettingsLabel(t, tt, "DeepSeek Flash")
	if err := tt.Click("编辑模型：DeepSeek Flash"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.modelForm.more {
		t.Fatal("model form started with More expanded")
	}
	if _, ok := tt.Find("模型 ID"); !ok {
		t.Fatal("model form does not show the model ID")
	}
	if _, ok := tt.Find("是否支持图片输入"); !ok {
		t.Fatal("model form does not show the image input switch")
	}
	if _, ok := tt.Find("模型名称"); ok {
		t.Fatal("model form shows the model name before More")
	}
	if _, ok := tt.Find("思考等级"); ok {
		t.Fatal("model form shows request parameters before More")
	}
	a.modelForm.more = true
	a.bump()
	tt.Frame()
	if _, ok := tt.Find("模型名称"); !ok {
		t.Fatal("model More did not reveal the model name")
	}
	if _, ok := tt.Find("思考等级"); !ok {
		t.Fatal("model More did not reveal request parameters")
	}
}

func TestNewModelsDefaultToImageInputEnabled(t *testing.T) {
	a := modelSettingsTestApp(core.DefaultConfig())
	a.startCustomModelForm(a.draft.Providers[0].ID)
	if !a.modelForm.vision {
		t.Fatal("custom model did not default to image input enabled")
	}
	a.startCatalogModelForm(a.draft.Providers[0].ID, modelsdev.Model{ID: "text-only", Name: "Text only", Vision: false})
	if !a.modelForm.vision {
		t.Fatal("catalog model did not default to image input enabled")
	}
}

func TestHiddenFormValidationRevealsMore(t *testing.T) {
	a := modelSettingsTestApp(core.DefaultConfig())
	a.editProvider(a.draft.Providers[0].ID)
	a.providerForm.baseURL = "not-a-url"
	if a.applyProviderForm(false) || !a.providerForm.more {
		t.Fatal("invalid hidden provider endpoint did not reveal More")
	}
	a.editModel(a.draft.CurrentModelID)
	a.modelForm.parameters.Temperature = "9"
	if a.applyModelForm(false) || !a.modelForm.more {
		t.Fatal("invalid hidden model parameter did not reveal More")
	}
}
