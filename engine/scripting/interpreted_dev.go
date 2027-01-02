//go:build dev

package scripting

import (
	"context"
	"fmt"
	"os"
	"reflect"
	"time"

	_ "github.com/traefik/yaegi/v2/aot/all" // gob, json and fmt that see script types
	"github.com/traefik/yaegi/v2/vm"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// The api package as interpreted code sees it.
func init() {
	vm.RegisterNativePackage(&vm.Package{
		Path: apiPath,
		Funcs: map[string]reflect.Value{
			"NewLoader":         reflect.ValueOf(refuseLoader),
			"RegisterComponent": reflect.ValueOf(refuseComponent),
			"Compile":           reflect.ValueOf(refuseCompile),
			"NoLimits":          reflect.ValueOf(api.NoLimits),
			"TurnStep":          reflect.ValueOf(api.TurnStep),
			"FromPackages":      reflect.ValueOf(script.Bring),
			"IsCompiled":        reflect.ValueOf(api.IsCompiled),
			"IsFromCompiled":    reflect.ValueOf(api.IsFromCompiled),
			"DataInUse":         reflect.ValueOf(api.DataInUse),
			"UseData":           reflect.ValueOf(api.UseData),
			"ParseColor":        reflect.ValueOf(api.ParseColor),
			"NewHexColor":       reflect.ValueOf(api.NewHexColor),
			"NewEntityID":       reflect.ValueOf(api.NewEntityID),
			"MustEntityID":      reflect.ValueOf(api.MustEntityID),
			"NewComponentName":  reflect.ValueOf(api.NewComponentName),
			"MustComponentName": reflect.ValueOf(api.MustComponentName),
			"NewFieldName":      reflect.ValueOf(api.NewFieldName),
			"NewTableName":      reflect.ValueOf(api.NewTableName),
			"NewEntryKey":       reflect.ValueOf(api.NewEntryKey),
			"NewRefName":        reflect.ValueOf(api.NewRefName),
			"NewGizmo":          reflect.ValueOf(api.NewGizmo),
			"NewScriptName":     reflect.ValueOf(api.NewScriptName),
			"NewToolID":         reflect.ValueOf(api.NewToolID),
			"NewControlID":      reflect.ValueOf(api.NewControlID),
			"NewMarkName":       reflect.ValueOf(api.NewMarkName),
			"PathTo":            reflect.ValueOf(api.PathTo),
		},
		Vars: map[string]reflect.Value{
			"ActionLeft":    reflect.ValueOf(&api.ActionLeft),
			"ActionRight":   reflect.ValueOf(&api.ActionRight),
			"ActionUp":      reflect.ValueOf(&api.ActionUp),
			"ActionDown":    reflect.ValueOf(&api.ActionDown),
			"ActionConfirm": reflect.ValueOf(&api.ActionConfirm),
			"ActionBack":    reflect.ValueOf(&api.ActionBack),
		},
		Wrappers: map[string]reflect.Type{
			"InGame":  reflect.TypeFor[api.InGameWrapper](),
			"Subject": reflect.TypeFor[api.SubjectWrapper](),
		},
		Types: map[string]reflect.Type{
			"System":  reflect.TypeFor[api.System](),
			"Loader":  reflect.TypeFor[api.Loader](),
			"InGame":  reflect.TypeFor[api.InGame](),
			"Subject": reflect.TypeFor[api.Subject](),
			"Game":    reflect.TypeFor[api.Game](),
			"Wanted":  reflect.TypeFor[api.Wanted](),
			"Running": reflect.TypeFor[api.Running](),
			"Disk":    reflect.TypeFor[api.Disk](),
			"Audio":   reflect.TypeFor[api.Audio](),
			"Input":   reflect.TypeFor[api.Input](),
			"Screen":  reflect.TypeFor[api.Screen](),

			"Brought":      reflect.TypeFor[api.Brought](),
			"BroughtData":  reflect.TypeFor[api.BroughtData](),
			"BroughtBlock": reflect.TypeFor[api.BroughtBlock](),
			"GameData":     reflect.TypeFor[api.GameData](),
			"Entries":      reflect.TypeFor[api.Entries](),

			"BroughtTool":      reflect.TypeFor[api.BroughtTool](),
			"BroughtWorkbench": reflect.TypeFor[api.BroughtWorkbench](),
			"BroughtPreview":   reflect.TypeFor[api.BroughtPreview](),
			"PreviewRun":       reflect.TypeFor[api.PreviewRun](),

			"Component":     reflect.TypeFor[api.Component](),
			"ComponentType": reflect.TypeFor[api.ComponentType](),
			"ComponentName": reflect.TypeFor[api.ComponentName](),
			"Limits":        reflect.TypeFor[api.Limits](),

			"Vec2":       reflect.TypeFor[api.Vec2](),
			"Vec3":       reflect.TypeFor[api.Vec3](),
			"Entity":     reflect.TypeFor[api.Entity](),
			"EntityID":   reflect.TypeFor[api.EntityID](),
			"Context":    reflect.TypeFor[api.Context](),
			"Kind":       reflect.TypeFor[api.Kind](),
			"Value":      reflect.TypeFor[api.Value](),
			"Field":      reflect.TypeFor[api.Field](),
			"FieldName":  reflect.TypeFor[api.FieldName](),
			"TableName":  reflect.TypeFor[api.TableName](),
			"EntryKey":   reflect.TypeFor[api.EntryKey](),
			"DataID":     reflect.TypeFor[api.DataID](),
			"FieldPath":  reflect.TypeFor[api.FieldPath](),
			"FieldStep":  reflect.TypeFor[api.FieldStep](),
			"Snapshot":   reflect.TypeFor[api.Snapshot](),
			"Timer":      reflect.TypeFor[api.Timer](),
			"Color":      reflect.TypeFor[api.Color](),
			"HexColor":   reflect.TypeFor[api.HexColor](),
			"View":       reflect.TypeFor[api.View](),
			"Cell":       reflect.TypeFor[api.Cell](),
			"Map":        reflect.TypeFor[api.Map](),
			"Curve":      reflect.TypeFor[api.Curve](),
			"CurvePoint": reflect.TypeFor[api.CurvePoint](),
			"PathRules":  reflect.TypeFor[api.PathRules](),

			"ImageRef":          reflect.TypeFor[api.ImageRef](),
			"SoundRef":          reflect.TypeFor[api.SoundRef](),
			"ModelRef":          reflect.TypeFor[api.ModelRef](),
			"FontRef":           reflect.TypeFor[api.FontRef](),
			"TemplateRef":       reflect.TypeFor[api.TemplateRef](),
			"SceneRef":          reflect.TypeFor[api.SceneRef](),
			"Sprite":            reflect.TypeFor[api.Sprite](),
			"Sheet":             reflect.TypeFor[api.Sheet](),
			"Animation":         reflect.TypeFor[api.Animation](),
			"Named":             reflect.TypeFor[api.Named](),
			"RefKind":           reflect.TypeFor[api.RefKind](),
			"RefType":           reflect.TypeFor[api.RefType](),
			"RefName":           reflect.TypeFor[api.RefName](),
			"SheetRef":          reflect.TypeFor[api.SheetRef](),
			"ActionRef":         reflect.TypeFor[api.ActionRef](),
			"EntityRef":         reflect.TypeFor[api.EntityRef](),
			"AnimationRef":      reflect.TypeFor[api.AnimationRef](),
			"TileGroup":         reflect.TypeFor[api.TileGroup](),
			"TileGroupRef":      reflect.TypeFor[api.TileGroupRef](),
			"FrameGroup":        reflect.TypeFor[api.FrameGroup](),
			"Origin":            reflect.TypeFor[api.Origin](),
			"Filter":            reflect.TypeFor[api.Filter](),
			"Text":              reflect.TypeFor[api.Text](),
			"Camera":            reflect.TypeFor[api.Camera](),
			"Fixed":             reflect.TypeFor[api.Fixed](),
			"Area":              reflect.TypeFor[api.Area](),
			"Realtime":          reflect.TypeFor[api.Realtime](),
			"DepthSort":         reflect.TypeFor[api.DepthSort](),
			"Projection":        reflect.TypeFor[api.Projection](),
			"Transform3D":       reflect.TypeFor[api.Transform3D](),
			"Facing":            reflect.TypeFor[api.Facing](),
			"Turn":              reflect.TypeFor[api.Turn](),
			"Shape3D":           reflect.TypeFor[api.Shape3D](),
			"Form":              reflect.TypeFor[api.Form](),
			"Model":             reflect.TypeFor[api.Model](),
			"MeshShape":         reflect.TypeFor[api.MeshShape](),
			"Mesh":              reflect.TypeFor[api.Mesh](),
			"MeshPoint":         reflect.TypeFor[api.MeshPoint](),
			"ModelAnimationRef": reflect.TypeFor[api.ModelAnimationRef](),
			"Light":             reflect.TypeFor[api.Light](),
			"Shading":           reflect.TypeFor[api.Shading](),
			"Surroundings":      reflect.TypeFor[api.Surroundings](),
			"Camera3D":          reflect.TypeFor[api.Camera3D](),
			"Hit":               reflect.TypeFor[api.Hit](),
			"View3D":            reflect.TypeFor[api.View3D](),
			"Ray":               reflect.TypeFor[api.Ray](),
			"Button":            reflect.TypeFor[api.Button](),
			"Panel":             reflect.TypeFor[api.Panel](),
			"Window":            reflect.TypeFor[api.Window](),
			"Menu":              reflect.TypeFor[api.Menu](),
			"Theme":             reflect.TypeFor[api.Theme](),
			"Stack":             reflect.TypeFor[api.Stack](),
			"Anchor":            reflect.TypeFor[api.Anchor](),
			"TextAlign":         reflect.TypeFor[api.TextAlign](),
			"Direction":         reflect.TypeFor[api.Direction](),
			"StackAlign":        reflect.TypeFor[api.StackAlign](),
			"Side":              reflect.TypeFor[api.Side](),
			"Voice":             reflect.TypeFor[api.Voice](),
			"Picture":           reflect.TypeFor[api.Picture](),
			"Picture3D":         reflect.TypeFor[api.Picture3D](),
			"Overlay":           reflect.TypeFor[api.Overlay](),
			"OverlayType":       reflect.TypeFor[api.OverlayType](),
			"Lines":             reflect.TypeFor[api.Lines](),
			"DataTable":         reflect.TypeFor[api.DataTable](),
			"DataEntry":         reflect.TypeFor[api.DataEntry](),
			"Types":             reflect.TypeFor[api.Types](),
			"ScriptType":        reflect.TypeFor[api.ScriptType](),
			"DataType":          reflect.TypeFor[api.DataType](),
			"StructShape":       reflect.TypeFor[api.StructShape](),
			"PreviewHandle":     reflect.TypeFor[api.PreviewHandle](),
			"FieldShape":        reflect.TypeFor[api.FieldShape](),
			"Gizmo":             reflect.TypeFor[api.Gizmo](),
			"ScriptName":        reflect.TypeFor[api.ScriptName](),
			"ToolID":            reflect.TypeFor[api.ToolID](),
			"ControlID":         reflect.TypeFor[api.ControlID](),
			"MarkName":          reflect.TypeFor[api.MarkName](),
			"BlockShape":        reflect.TypeFor[api.BlockShape](),
			"BlockKind":         reflect.TypeFor[api.BlockKind](),
			"Shape":             reflect.TypeFor[api.Shape](),

			"ToolType":        reflect.TypeFor[api.ToolType](),
			"WorkbenchType":   reflect.TypeFor[api.WorkbenchType](),
			"CommandType":     reflect.TypeFor[api.CommandType](),
			"Shortcut":        reflect.TypeFor[api.Shortcut](),
			"ToolCall":        reflect.TypeFor[api.ToolCall](),
			"ToolAnswer":      reflect.TypeFor[api.ToolAnswer](),
			"ToolEntry":       reflect.TypeFor[api.ToolEntry](),
			"ToolControl":     reflect.TypeFor[api.ToolControl](),
			"ToolControlKind": reflect.TypeFor[api.ToolControlKind](),
			"ToolAct":         reflect.TypeFor[api.ToolAct](),
			"ToolActKind":     reflect.TypeFor[api.ToolActKind](),
			"ToolChild":       reflect.TypeFor[api.ToolChild](),
			"ToolMark":        reflect.TypeFor[api.ToolMark](),
			"ToolMarkKind":    reflect.TypeFor[api.ToolMarkKind](),
			"Plane":           reflect.TypeFor[api.Plane](),

			"Key":        reflect.TypeFor[api.Key](),
			"KeyPressed": reflect.TypeFor[api.KeyPressed](),
			"Action":     reflect.TypeFor[api.Action](),

			"Pointer":        reflect.TypeFor[api.Pointer](),
			"Scrolled":       reflect.TypeFor[api.Scrolled](),
			"PointerEntered": reflect.TypeFor[api.PointerEntered](),
			"PointerLeft":    reflect.TypeFor[api.PointerLeft](),
			"Clicked":        reflect.TypeFor[api.Clicked](),
			"DragStarted":    reflect.TypeFor[api.DragStarted](),
			"Dragged":        reflect.TypeFor[api.Dragged](),
			"DragEnded":      reflect.TypeFor[api.DragEnded](),
			"Dropped":        reflect.TypeFor[api.Dropped](),
			"Pressed":        reflect.TypeFor[api.Pressed](),
			"Selected":       reflect.TypeFor[api.Selected](),
		},
	})
}

// stepLimit is how much a script may do in one call. It stops an endless loop
// after about half a second.
const stepLimit = 250_000_000

// toolLimit is how long a tool can take. It stops one that waits for something forever.
const toolLimit = 2 * time.Second

// Interpreted is a Host whose scripts run in Yaegi.
type Interpreted struct {
	plugin *vm.Plugin
	host   *vm.Object
	limit  context.Context // when what runs now is stopped; nil for never
}

// Load interprets the scripts package pkg of the Go module in dir. The package
// must have a function Host() *script.Host.
func Load(dir paths.OnDisk, pkg string) (*Interpreted, error) {
	modes, err := modesFor(dir)
	if err != nil {
		return nil, err
	}
	p, err := vm.Load(vm.Options{
		Dir:              string(dir),
		GoList:           true, // finds the engine when the game is a module of its own
		AOT:              true,
		StaleAOTFallback: true,
		Modes:            modes,
		Budget:           stepLimit,
		Cancel:           true, // for toolLimit
		GoPanic:          failed,
		Stdout:           os.Stdout,
		Stderr:           os.Stderr,
	}, pkg)
	if err != nil {
		return nil, err
	}
	res, err := p.Call(context.Background(), "Host")
	if err != nil {
		p.Close()
		return nil, err
	}
	if len(res) != 1 {
		p.Close()
		return nil, fmt.Errorf("%s: Host must return one *script.Host", pkg)
	}
	return &Interpreted{plugin: p, host: res[0]}, nil
}

// within is for Manager.Within.
func (h *Interpreted) within(limit time.Duration, run func()) bool {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	h.limit = ctx
	defer func() { h.limit = nil }()
	run()
	return ctx.Err() == nil
}

// Notes are remarks from the interpreter about the load.
func (h *Interpreted) Notes() []string { return h.plugin.Notes }

// Close stops the interpreter.
func (h *Interpreted) Close() error { return h.plugin.Close() }

func (h *Interpreted) Systems() ([]api.Loader, error) { return call1[[]api.Loader](h, "Systems") }

func (h *Interpreted) Names() ([]api.ScriptName, error) {
	return call1[[]api.ScriptName](h, "Names")
}

func (h *Interpreted) Create(id int, name api.ScriptName, ctx api.Context) error {
	return h.call("Create", id, name, ctx)
}

func (h *Interpreted) CreatePreview(id int, name api.ScriptName, ctx api.Context) error {
	return h.call("CreatePreview", id, name, ctx)
}

func (h *Interpreted) Remove(id int) error { return h.call("Remove", id) }

func (h *Interpreted) Stop(id int) error { return h.call("Stop", id) }

func (h *Interpreted) Start(id int) error { return h.call("Start", id) }

func (h *Interpreted) Update(id int, dt float64) error { return h.call("Update", id, dt) }

func (h *Interpreted) Overlay(id int, lines api.Lines) error { return h.call("Overlay", id, lines) }

func (h *Interpreted) Settle(id int) error { return h.call("Settle", id) }

func (h *Interpreted) Post(entity api.EntityID, message any) error {
	return h.call("Post", entity, message)
}

func (h *Interpreted) Handles(entity api.EntityID, message any) (bool, error) {
	return call1[bool](h, "Handles", entity, message)
}

func (h *Interpreted) Assign() error { return h.call("Assign") }

func (h *Interpreted) Waiting() (int, error) { return call1[int](h, "Waiting") }

func (h *Interpreted) Deliver() ([]string, error) { return call1[[]string](h, "Deliver") }

func (h *Interpreted) Receiving() (int, error) { return call1[int](h, "Receiving") }

func (h *Interpreted) Drop() error { return h.call("Drop") }

func (h *Interpreted) Fields(id int) ([]api.Field, error) {
	return call1[[]api.Field](h, "Fields", id)
}

func (h *Interpreted) SetField(id int, name api.FieldName, v api.Value) error {
	return h.call("SetField", id, name, v)
}

func (h *Interpreted) Types() (api.Types, error) {
	return call1[api.Types](h, "Types")
}

func (h *Interpreted) LoadData(data []api.DataTable) error { return h.call("LoadData", data) }

func (h *Interpreted) UseData() error { return h.call("UseData") }

func (h *Interpreted) RunTool(call api.ToolCall) (api.ToolAnswer, error) {
	ctx, cancel := context.WithTimeout(context.Background(), toolLimit)
	defer cancel()
	answer, err := call1In[api.ToolAnswer](ctx, h, "RunTool", call)
	if err != nil && ctx.Err() != nil {
		err = fmt.Errorf("the tool was stopped, because it was not done after %v", toolLimit)
	}
	return answer, err
}

func (h *Interpreted) Save(id int) (api.Snapshot, error) {
	return call1[api.Snapshot](h, "Save", id)
}

func (h *Interpreted) Restore(id int, snap api.Snapshot, ctx api.Context) ([]string, error) {
	return call1[[]string](h, "Restore", id, snap, ctx)
}

// call calls a method whose only result is an error.
func (h *Interpreted) call(method string, args ...any) error {
	res, err := h.host.Call(h.usual(), method, args...)
	if err != nil {
		return err
	}
	return asError(res[0])
}

// usual returns the context of calls without a limit of their own.
func (h *Interpreted) usual() context.Context {
	if h.limit != nil {
		return h.limit
	}
	return context.Background()
}

// call1 calls a method that returns a T, or a T and an error.
func call1[T any](h *Interpreted, method string, args ...any) (T, error) {
	return call1In[T](h.usual(), h, method, args...)
}

func call1In[T any](ctx context.Context, h *Interpreted, method string, args ...any) (T, error) {
	var zero T
	res, err := h.host.Call(ctx, method, args...)
	if err != nil {
		return zero, err
	}
	v, err := res[0].Interface()
	if err != nil {
		return zero, err
	}
	out, ok := v.(T)
	if !ok && v != nil {
		return zero, fmt.Errorf("%s returned %T, want %T", method, v, zero)
	}
	if len(res) == 2 {
		return out, asError(res[1])
	}
	return out, nil
}

func asError(o *vm.Object) error {
	v, err := o.Interface()
	if err != nil {
		return err
	}
	e, _ := v.(error)
	return e
}
