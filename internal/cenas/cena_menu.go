package cenas

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/config"
	"github.com/gleberphant/go-cat-and-mouse/internal/globals"
)

const (
	opcaoJogar int = iota
	opcaoSalvar
	opcaoSair
)

type opcaoMenu struct {
	texto  string
	valido bool
	funcao func()
}

type cenaMenu struct {
	cenaBase
	opcoes     []opcaoMenu
	indexOpcao int
	executar   func()
	versao     string
}

func novaCenaMenu(dt *DadosTransicao, progresso *config.ProgressoJogo) (*cenaMenu, error) {
	dt.ProximaCenaTipo = JOGO
	return &cenaMenu{
		cenaBase: cenaBase{
			cenaTipo:  MENU,
			corFundo:  rl.Blue,
			dt:        dt,
			progresso: progresso,
		},
		executar:   nil,
		indexOpcao: 0,
	}, nil
}

func (c *cenaMenu) Carregar() error {
	err := c.cenaBase.Carregar()

	c.versao = globals.Versao
	rl.TraceLog(rl.LogDebug, "Versão: %s", c.versao)
	if err != nil {
		return err
	}

	c.opcoes = []opcaoMenu{
		opcaoJogar: {
			texto:  "JOGAR",
			valido: true,
			funcao: func() {
				c.sairDaCena = true
				c.dt.ProximaCenaTipo = JOGO
			}},
		opcaoSalvar: {
			texto:  "SALVAR",
			valido: false,
			funcao: func() {
				c.sairDaCena = true
				c.dt.ProximaCenaTipo = MENU
			}},
		opcaoSair: {
			texto:  "SAIR",
			valido: true,
			funcao: func() {
				c.sairDaCena = true
				c.dt.ProximaCenaTipo = SAIR
			}}}

	return nil
}

func (c *cenaMenu) ControleEntradas() {
	c.cenaBase.ControleEntradas()
	if rl.IsKeyPressed(rl.KeyUp) {
		//c.indexOpcao = max(0, c.indexOpcao-1)
		c.indexOpcao = (c.indexOpcao + len(c.opcoes) - 1) % len(c.opcoes)

	}

	if rl.IsKeyPressed(rl.KeyDown) {
		//c.indexOpcao = min(len(c.opcoes)-1, c.indexOpcao+1)
		c.indexOpcao = (c.indexOpcao + 1) % len(c.opcoes)

	}

	if rl.IsKeyPressed(rl.KeyEnter) {
		if c.opcoes[c.indexOpcao].valido {
			c.executar = c.opcoes[c.indexOpcao].funcao
		}

	}

	if rl.IsKeyPressed(rl.KeyEscape) || rl.WindowShouldClose() {

		c.executar = c.opcoes[opcaoSair].funcao

	}

}

func (c *cenaMenu) AtualizacaoCena() {

	if c.executar != nil {
		c.executar()
		c.executar = nil
	}
}

func (c *cenaMenu) DesenhoCena() {

	rl.BeginDrawing()
	rl.ClearBackground(c.corFundo)
	rl.DrawText("GO CAT AND MOUSE ", 20, 100, 60, rl.White)
	rl.DrawText("Feito por : Handerson Gleber", 20, int32(globals.GC.AlturaTela-90), 20, rl.White)
	rl.DrawText("Versao : "+c.versao, 20, int32(globals.GC.AlturaTela-60), 20, rl.White)

	for i := range c.opcoes {
		corTexto := rl.White

		rotulo := fmt.Sprintf("[ %s ]", c.opcoes[i].texto)

		if i == c.indexOpcao {
			corTexto = rl.Green
			rotulo = fmt.Sprintf(">> [ %s ]", c.opcoes[i].texto)
		}

		if !c.opcoes[i].valido {
			corTexto = rl.Gray

		}

		rl.DrawText(rotulo, 30, 260+int32(i*40), 40, corTexto)
	}

	rl.EndDrawing()

}
