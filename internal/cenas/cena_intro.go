package cenas

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/config"
)

type cenaIntro struct {
	cenaBase
}

func novaCenaIntro(dt *DadosTransicao, progresso *config.ProgressoJogo) (*cenaIntro, error) {
	dt.ProximaCenaTipo = MENU

	return &cenaIntro{
		cenaBase: cenaBase{
			cenaTipo:  INTRO,
			corFundo:  rl.Gray,
			dt:        dt,
			progresso: progresso,
		},
	}, nil
}
func (c *cenaIntro) ControleEntradas() {
	c.cenaBase.ControleEntradas()

	if rl.IsKeyPressed(rl.KeyEnter) {
		c.sairDaCena = true
	}
}

func (c *cenaIntro) DesenhoCena() {

	rl.BeginDrawing()
	rl.ClearBackground(c.corFundo)
	rl.DrawText("CENA :"+c.cenaTipo.String()+" ", 20, 100, 60, rl.White)
	rl.DrawText("[ENTER]  = próxima cena ", 20, 260, 40, rl.White)
	rl.DrawText("[ESC]    = sair", 20, 300, 40, rl.White)
	rl.EndDrawing()

}
