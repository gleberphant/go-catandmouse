package cenas

import (
	"fmt"

	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/config"
	"github.com/gleberphant/go-cat-and-mouse/internal/entidades"
	"github.com/gleberphant/go-cat-and-mouse/internal/fases"
	"github.com/gleberphant/go-cat-and-mouse/internal/globals"
	"github.com/gleberphant/go-cat-and-mouse/internal/sprites"
)

//type telaFunc func()

type cenaJogo struct {
	cenaBase
	jogador *entidades.Jogador
	fase    *fases.Fase
	vitoria bool
	derrota bool

	camera   rl.Camera2D
	comandos []func()

	//mapaComandos map[uint8]comando
	//mapaTeclas   map[int32]uint8
	mapaComandos []Comando
	atlas        *sprites.Atlas
}

func novaCenaJogo(dt *DadosTransicao, progresso *config.ProgressoJogo) (*cenaJogo, error) {

	dt.ProximaCenaTipo = GAMEOVER
	return &cenaJogo{
		cenaBase: cenaBase{
			cenaTipo:  JOGO,
			corFundo:  rl.Green,
			dt:        dt,
			progresso: progresso,
		},
		jogador: entidades.NovoJogador(rl.NewRectangle(32, 32, 24, 24), nil),
		fase:    fases.NovaFase(),
		camera: rl.Camera2D{
			Offset:   rl.Vector2{X: float32(globals.GC.LarguraTela / 2), Y: float32(globals.GC.AlturaTela / 2)},
			Rotation: 0.0,
			Zoom:     1.0,
		},
		atlas:        nil,
		mapaComandos: nil, //make([]Comando, 0, 10),
	}, nil
}

func (c *cenaJogo) Carregar() error {
	err := c.cenaBase.Carregar()
	if err != nil {
		rl.TraceLog(rl.LogFatal, "Error %s", err.Error())
	}

	rl.TraceLog(rl.LogDebug, "Carregar Fase Nivel: %d ", c.progresso.NivelAtual)
	c.atlas = sprites.NovoAtlas("./recursos/", "sprite-atlas.json")

	//c.fase = fases.NovaFase()
	err = c.fase.Carregar(c.progresso.NivelAtual, c.atlas)
	if err != nil {
		rl.TraceLog(rl.LogFatal, "Error %s", err.Error())
	}

	c.jogador.Carregar(c.atlas)

	c.jogador.SetPosicao(
		float32(rl.GetRandomValue(10, 800)),
		float32(rl.GetRandomValue(10, 800)),
	)
	c.jogador.Box = c.fase.PegarPosicaoValida(c.jogador.Box)

	c.jogador.Pontos = c.progresso.Pontuacao
	c.camera.Target = c.jogador.Posicao()

	c.dt.Vitoria = false

	// todo: implementar mapeamento de teclas de arquivo de configuração
	mapaTeclas := map[uint8][]int32{
		CIMA:     {rl.KeyW, rl.KeyUp},
		BAIXO:    {rl.KeyS, rl.KeyDown},
		ESQUERDA: {rl.KeyA, rl.KeyLeft},
		DIREITA:  {rl.KeyD, rl.KeyRight},
		ACAO:     {rl.KeySpace},
		ZOOM_IN:  {rl.KeyZ},
		ZOOM_OUT: {rl.KeyX},
	}

	c.mapaComandos = []Comando{
		CIMA: {
			teclas:  mapaTeclas[CIMA],
			comando: func() { c.jogador.Controle(entidades.CIMA) },
		},
		BAIXO: {
			teclas:  mapaTeclas[BAIXO],
			comando: func() { c.jogador.Controle(entidades.BAIXO) },
		},
		ESQUERDA: {
			teclas:  mapaTeclas[ESQUERDA],
			comando: func() { c.jogador.Controle(entidades.ESQUERDA) },
		},
		DIREITA: {
			teclas:  mapaTeclas[DIREITA],
			comando: func() { c.jogador.Controle(entidades.DIREITA) },
		},
		ACAO: {
			teclas:  mapaTeclas[ACAO],
			comando: func() {},
		},
		ZOOM_IN: {
			teclas:  mapaTeclas[ZOOM_IN],
			comando: func() { c.camera.Zoom += 0.1 },
		},
		ZOOM_OUT: {
			teclas:  mapaTeclas[ZOOM_OUT],
			comando: func() { c.camera.Zoom = max(0.1, c.camera.Zoom-0.1) },
		},
	}

	return nil
}

func (c *cenaJogo) Descarregar() error {
	err := c.cenaBase.Descarregar()

	rl.TraceLog(rl.LogDebug, "[Descarregar fase]")

	if c.fase != nil {
		c.fase.DescarregarFase()
		c.fase = nil
	}

	if c.atlas != nil && c.atlas.AtlasTextura != nil {
		rl.UnloadTexture(*c.atlas.AtlasTextura)
		c.atlas = nil
	}

	return err
}

func (c *cenaJogo) ControleEntradas() {

	c.cenaBase.ControleEntradas()

	// simula vitoria para debug
	if globals.GC.Debug {
		if rl.IsKeyPressed(rl.KeyBackspace) {
			rl.TraceLog(rl.LogDebug, "VITORIA !! Proxima Fase >> ")
			c.pause = false
			c.vitoria = true
			return
		}
		if rl.IsKeyPressed(rl.KeyOne) {
			c.jogador.GanharPonto()
		}
		if rl.IsKeyPressed(rl.KeyTwo) {
			c.jogador.SofrerDano(1)
		}
		if rl.IsKeyPressed(rl.KeyThree) {
			c.jogador.Vidas++
		}
		if rl.IsKeyPressed(rl.KeyFour) {
			c.jogador.Comer(-10)

		}
	}

	// controle do pause

	if rl.IsKeyPressed(rl.KeyP) {
		c.pause = !c.pause
	}

	if c.pause {
		return
	}

	for _, comando := range c.mapaComandos {
		for _, tecla := range comando.teclas {
			if rl.IsKeyDown(tecla) {
				c.comandos = append(c.comandos, comando.comando)
				break
			}
		}

	}

	c.fase.Controle(c.jogador)

}
func (c *cenaJogo) AtualizacaoCena() {

	dt := rl.GetFrameTime()
	if c.pause {
		return
	}

	//checar condicoes de vitoria ou derrota; se derrotado ou vitorioso retorna imediato
	if c.verificarVitoriaOuDerrota() {
		return
	}

	// executa fila de comandos depois zera os comandos
	for i := range c.comandos {
		c.comandos[i]()
	}
	c.comandos = c.comandos[:0]

	// atualizar jogador
	c.fase.ChecarColisoes(c.jogador)

	c.jogador.Atualizar(dt)
	// atualizar
	c.fase.Atualizar(dt)

}

func (c *cenaJogo) verificarVitoriaOuDerrota() bool {

	//condicoes vitoria
	if c.fase.NumItens() < 1 || c.vitoria {
		c.vitoria = true
		c.dt.Vitoria = true
		c.dt.ProximaCenaTipo = GAMEOVER
		c.progresso.Pontuacao = c.jogador.Pontos
		c.progresso.NivelAtual++
		c.sairDaCena = true
		return true
	}

	//condicoes derrotass
	if c.jogador.Morto || c.derrota {
		c.derrota = true
		c.dt.Vitoria = false
		c.dt.ProximaCenaTipo = GAMEOVER
		c.progresso.NivelAtual = 0
		c.progresso.Pontuacao = 0
		c.sairDaCena = true
		return true
	}
	return false
}

func (c *cenaJogo) DesenhoCena() {

	if c.pause {
		c.telaPause()
		return
	}

	c.telaJogo()

}

// metodos privados -----------------------------
// desenhos
func (c *cenaJogo) telaJogo() {
	rl.BeginDrawing()
	rl.ClearBackground(rl.Black)

	rl.BeginMode2D(c.camera)

	c.camera.Target = c.jogador.Posicao()

	c.fase.Desenhar(c.camera, c.jogador.RaioVisao)

	c.jogador.Desenhar()

	// desenhar a fase e os inimigos

	// debug
	if globals.GC.Debug {
		c.debugCameraEVisao(&c.camera, c.jogador.RaioVisao)
	}

	rl.EndMode2D()

	c.desenhaInterfaceHUD()

	rl.EndDrawing()
}

func (c *cenaJogo) desenhaInterfaceHUD() {
	// parte da interface hud

	rl.DrawText(fmt.Sprintf("Nivel: %02d", c.progresso.NivelAtual), 20, 20, 20, rl.White)
	rl.DrawText(fmt.Sprintf("Pontuação: %02d  Itens restantes:  %02d", c.jogador.Pontos, c.fase.NumItens()), 20, 40, 20, rl.White)
	rl.DrawText(fmt.Sprintf("| Vidas: %-12s | Fome: %02d |", strings.Repeat("[*]", max(0, c.jogador.Vidas)), c.jogador.Fome()), 20, 80, 20, rl.White)

}

func (c *cenaJogo) debugCameraEVisao(camera *rl.Camera2D, raioVisaoJogador float32) {
	// desenha campo de visão jogador
	rl.DrawCircleLines(
		int32(camera.Target.X),
		int32(camera.Target.Y),
		raioVisaoJogador,
		rl.Red,
	)
	// desenha campo de visão da camera
	rl.DrawRectangleLines(
		int32(camera.Target.X-c.camera.Offset.X+5),
		int32(camera.Target.Y-c.camera.Offset.Y+5),
		int32(c.camera.Offset.X-5)*2,
		int32(c.camera.Offset.Y-5)*2,
		rl.Red,
	)
}

func (c *cenaJogo) telaPause() {
	rl.BeginDrawing()
	rl.DrawRectangle(200, 220, 500, 160, rl.DarkGray)

	rl.DrawText("PAUSE", 350, 240, 60, rl.White)
	rl.DrawText(fmt.Sprintf("NIVEL ATUAL: [%0.4d]", c.progresso.NivelAtual), 300, 320, 30, rl.White)
	rl.EndDrawing()
}
