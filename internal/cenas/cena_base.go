package cenas

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/config"
	"github.com/gleberphant/go-cat-and-mouse/internal/globals"
)

type cenaBase struct {
	pause      bool
	sairDaCena bool

	cenaTipo CenaTipo
	corFundo rl.Color

	dt        *DadosTransicao
	progresso *config.ProgressoJogo
	fonte     rl.Font
}

func (c *cenaBase) Carregar() error {
	c.pause = false
	c.sairDaCena = false
	c.fonte = rl.GetFontDefault()

	return nil
}

func (c *cenaBase) Descarregar() error {
	for rl.GetKeyPressed() != 0 {
	}
	for rl.GetCharPressed() != 0 {
	}

	return nil
}

func (c *cenaBase) DeveSairDaCena() bool {
	return c.sairDaCena
}

func (c *cenaBase) ProximaCenaTipo() CenaTipo {
	return c.dt.ProximaCenaTipo
}

func (c *cenaBase) ControleEntradas() {

	if rl.WindowShouldClose() || rl.IsKeyPressed(rl.KeyEscape) {
		c.sairDaCena = true
		c.dt.ProximaCenaTipo = SAIR
	}

	//debug proxima cena
	// if rl.IsKeyPressed(rl.KeyEnter) && globals.GC.Debug {
	// 	c.sairDaCena = true

	// }

	if rl.IsKeyPressed(rl.KeyF1) {
		globals.GC.Debug = !globals.GC.Debug

	}

	// if rl.IsKeyPressed(rl.KeyP) {
	// 	c.pause = !c.pause
	// }
}

func (c *cenaBase) AtualizacaoCena() {

}

func (c *cenaBase) DesenhoCena() {

}
