package entidades

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/sprites"
)

type Objeto struct {
	Box    rl.Rectangle
	Morto  bool
	cor    rl.Color
	atlas  *sprites.Atlas
	sprite string
}

func NovoObjeto(box rl.Rectangle,
	cor rl.Color,
	sprite string,
	atlas *sprites.Atlas,
) Objeto {
	return Objeto{
		Box:    box,
		cor:    cor,
		sprite: sprite,
		atlas:  atlas,
	}
}

func (b *Objeto) Carregar(atlas *sprites.Atlas) {
	b.atlas = atlas

}
func (b *Objeto) EstaMorto() bool {
	return b.Morto
}

func (b *Objeto) Matar() {
	b.Morto = true
}

func (b *Objeto) Posicao() rl.Vector2 {
	return rl.Vector2{X: b.Box.X, Y: b.Box.Y}
}

func (b *Objeto) SetPosicao(posX, posY float32) {
	b.Box.X = posX
	b.Box.Y = posY
}

func (b *Objeto) AreaColisao() rl.Rectangle {
	return b.Box
}

func (b *Objeto) ChecarColisao(alvo IColidivel) bool {

	return rl.CheckCollisionCircles(
		rl.Vector2{X: alvo.AreaColisao().X, Y: alvo.AreaColisao().Y},
		alvo.AreaColisao().Width, //raio1
		rl.Vector2{X: b.AreaColisao().X, Y: b.AreaColisao().Y},
		b.AreaColisao().Width, //raio2
	)
	// return rl.CheckCollisionRecs(
	// 	alvo.AreaColisao(),
	// 	b.AreaColisao(),
	// )
}

func (b *Objeto) Sombra() {
	rl.DrawCircleGradient(
		rl.Vector2{X: b.Box.X, Y: b.Box.Y},
		b.Box.Width,
		rl.Black,
		rl.ColorAlpha(rl.Black, 0),
	)
}

func (b *Objeto) desenharDebug() {

	areaColisao := b.AreaColisao()
	rl.DrawCircleLines(
		areaColisao.ToInt32().X,
		areaColisao.ToInt32().Y,
		areaColisao.Width,
		rl.Green,
	)
	//centro
	rl.DrawCircle(
		areaColisao.ToInt32().X-1,
		areaColisao.ToInt32().Y-1,
		2,
		rl.Green,
	)

}
