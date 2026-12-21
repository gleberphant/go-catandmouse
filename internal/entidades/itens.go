package entidades

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/globals"
	"github.com/gleberphant/go-cat-and-mouse/internal/sprites"
)

type Item struct {
	Objeto
}

func NovoItem(box rl.Rectangle, atlas *sprites.Atlas) *Item {
	return &Item{
		Objeto: NovoObjeto(box, rl.Green, "itens/queijo/0", atlas),
	}
}

func (i *Item) Reacao(alvo *Personagem) {
	i.Matar()
	alvo.GanharPonto()
}

func (i *Item) Atualizar(dt float32) {}
func (i *Item) Desenhar() {

	atlas := i.atlas
	i.Sombra()

	chave := i.sprite

	frame := atlas.AtlasDados.Frames[chave]

	var origin = rl.Vector2{
		X: frame.Frame.W / 4,
		Y: frame.Frame.H / 4,
	}

	var dest = rl.Rectangle{
		X:      i.Box.X,
		Y:      i.Box.Y,
		Width:  frame.Frame.W / 2,
		Height: frame.Frame.H / 2,
	}

	//i.Box.Width = frame.Frame.W / 3
	//i.Box.Height = frame.Frame.H / 3

	rl.DrawTexturePro(*atlas.AtlasTextura,
		rl.Rectangle{X: frame.Frame.X, Y: frame.Frame.Y, Width: frame.Frame.W, Height: frame.Frame.H}, //source,
		dest,     //dest
		origin,   //origin
		0,        //rotacao
		rl.White, //tint
	)

	//desenha area de colisão
	if globals.GC.Debug {
		i.desenharDebug()
	}

}
