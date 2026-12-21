// motor principal
package main

import (
	_ "embed"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/cenas"
	"github.com/gleberphant/go-cat-and-mouse/internal/config"
)

//go:embed VERSION
var versaoArquivo string

// função principal que executa a aplicação
func main() {

	if config.Versao == "" {
		config.Versao = strings.TrimSpace(versaoArquivo) + "-dev"
	}

	// inicializa raylib
	rl.SetTraceLogLevel(rl.LogDebug)
	rl.TraceLog(rl.LogDebug, "main(): INICIANDO RAYLIB ")
	rl.InitWindow(int32(config.GC.LarguraTela), int32(config.GC.AlturaTela), "GO CAT AND MOUSE")
	rl.SetTargetFPS(60)

	defer func() {
		rl.TraceLog(rl.LogDebug, "main(): DESCARREGAR RAYLIB ")
		rl.CloseWindow()
	}()

	// carregar progresso/progresso do jogo
	var progresso = config.ProgressoJogo{
		Pontuacao:  0,
		NivelAtual: 0,
	}

	// CARREGAR loop da aplicação
	rl.TraceLog(rl.LogDebug, "main(): CARREGAR MOTOR DE CENAS \n")

	var dt = cenas.DadosTransicao{
		ProximaCenaTipo: cenas.INTRO,
		Vitoria:         true,
	}

	if config.GC.Debug {
		dt.ProximaCenaTipo = cenas.MENU
	}

	// execute o loop enquanto a proxima cena não for SAIR ou nil
	rl.TraceLog(rl.LogDebug, "main(): EXECUTAR LOOP MOTOR DE CENAS \n")

	for dt.ProximaCenaTipo != cenas.SAIR {

		// fabricar a cena
		rl.TraceLog(rl.LogDebug, "main()for(): - Fabricando Cena : [%s]", dt.ProximaCenaTipo)
		cenaAtual, err := cenas.FabricarCena(&config.GC, &dt, &progresso)
		if err != nil {
			rl.TraceLog(rl.LogError, "Erro Fabricar ao Cena: [%s]", err.Error())
			break
		}

		// executar a centa
		dt.ProximaCenaTipo, err = func(cena cenas.ICena) (cenas.CenaTipo, error) {

			rl.TraceLog(rl.LogDebug, "main()for()func(): - Carregar Cena %T", cena)
			err = cena.Carregar()
			if err != nil {
				return cenas.SAIR, err
			}

			defer func() {
				rl.TraceLog(rl.LogDebug, "main()for()func(): Descarregar Cena %T", cena)
				err = cena.Descarregar()
				if err != nil {
					rl.TraceLog(rl.LogError, "Erro ao descarregar cena : %v", err)
				}
			}()

			rl.TraceLog(rl.LogDebug, "main()for()func(): Executar Cena ")

			for !cena.DeveSairDaCena() {

				cena.ControleEntradas()
				cena.AtualizacaoCena()
				cena.DesenhoCena()

			}

			return cena.ProximaCenaTipo(), nil

		}(cenaAtual)

		if err != nil {
			rl.TraceLog(rl.LogError, "Erro na execução da cena: [%s]", err.Error())
			break
		}

	}

}
