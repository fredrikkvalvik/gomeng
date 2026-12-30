package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

// Matcher sends its references to itself, and notes which of them are equal to those that
// arrive, and to those of its components.
type Matcher struct {
	Refs  Refs
	Equal []string
}

// Refs has a reference of each type.
type Refs struct {
	Image    script.ImageRef
	Sound    script.SoundRef
	Model    script.ModelRef
	Font     script.FontRef
	Template script.TemplateRef
	Scene    script.SceneRef
	Sheet    script.SheetRef
	Moves    script.AnimationRef
	Swims    script.ModelAnimationRef
	Tiles    script.TileGroupRef
	Action   script.ActionRef
	Idea     script.Ref[Idea]
	Entity   script.EntityRef
}

func (m *Matcher) ScriptName() string { return "Matcher" }

func (m *Matcher) Start(ctx script.Context) { ctx.Send(ctx.Ref(), m.Refs) }

func (m *Matcher) Update(ctx script.Context, dt float64) {}

func (m *Matcher) Handlers() []script.Handler { return []script.Handler{script.On(m.compare)} }

func (m *Matcher) compare(ctx script.Context, r Refs) {
	music, _ := script.Get[script.Music](ctx)
	sprite, _ := script.Get[script.Sprite](ctx)
	text, _ := script.Get[script.Text](ctx)
	equal := []string{}
	note := func(name string, same bool) {
		if same {
			equal = append(equal, name)
		}
	}
	note("Image", r.Image == m.Refs.Image && r.Image == sprite.Image)
	note("Sound", r.Sound == m.Refs.Sound && r.Sound == music.File)
	note("Model", r.Model == m.Refs.Model && r.Model != script.ModelRef{})
	note("Font", r.Font == m.Refs.Font && r.Font == text.Font)
	note("Template", r.Template == m.Refs.Template && map[script.TemplateRef]bool{r.Template: true}[m.Refs.Template])
	note("Scene", r.Scene == m.Refs.Scene && r.Scene != script.SceneRef{})
	note("Sheet", r.Sheet == m.Refs.Sheet && r.Sheet != sprite.Sheet)
	note("Moves", r.Moves == m.Refs.Moves && r.Moves != sprite.Animation && r.Moves.Sheet() == r.Sheet)
	note("Swims", r.Swims == m.Refs.Swims && r.Swims != script.ModelAnimationRef{} && r.Swims.Model() == r.Model)
	costs := map[script.TileGroupRef]float64{r.Tiles: 2}
	note("Tiles", r.Tiles == m.Refs.Tiles && r.Tiles != script.TileGroupRef{} && costs[m.Refs.Tiles] == 2)
	note("Action", r.Action == m.Refs.Action && r.Action == script.ActionBack)
	ideas := map[script.Ref[Idea]]bool{}
	for _, idea := range script.AllData[Idea]() {
		ideas[idea] = true
	}
	_, found := r.Idea.Get()
	note("Idea", r.Idea == m.Refs.Idea && r.Idea != script.Ref[Idea]{} && ideas[r.Idea] && found)
	note("Entity", r.Entity == m.Refs.Entity && r.Entity == ctx.Ref() && r.Entity != script.EntityRef{})
	m.Equal = equal
}
