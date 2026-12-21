// motor principal
package main

import (
	"embed"

	"fmt"
	"runtime/debug"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/cenas"
	"github.com/gleberphant/go-cat-and-mouse/internal/config"
	"github.com/gleberphant/go-cat-and-mouse/internal/globals"
)

//go:embed VERSION
var arquivosEmbutidos embed.FS

// função principal que executa a aplicação
func main() {

	// define versao do jogo conforme valor embutido
	globals.Versao = PegarVersao(&arquivosEmbutidos)
	fmt.Println("Cat nd Mouse Versão:", globals.Versao)

	// inicializa raylib
	rl.SetTraceLogLevel(rl.LogDebug)
	rl.TraceLog(rl.LogDebug, "main(): INICIANDO RAYLIB ")
	rl.InitWindow(int32(globals.GC.LarguraTela), int32(globals.GC.AlturaTela), "GO CAT AND MOUSE")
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

	if globals.GC.Debug {
		dt.ProximaCenaTipo = cenas.MENU
	}

	// execute o loop enquanto a proxima cena não for SAIR ou nil
	rl.TraceLog(rl.LogDebug, "main(): EXECUTAR LOOP MOTOR DE CENAS \n")

	for dt.ProximaCenaTipo != cenas.SAIR {

		// fabricar a cena
		rl.TraceLog(rl.LogDebug, "main()for(): - Fabricando Cena : [%s]", dt.ProximaCenaTipo)
		cenaAtual, err := cenas.FabricarCena(&dt, &progresso)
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
func PegarVersao(arquivosEmbutidos *embed.FS) string {

	var versao = globals.Versao

	if versao == "" {
		bytes, err := arquivosEmbutidos.ReadFile("VERSION")
		if err != nil {
			panic(err)
		}

		versao = strings.TrimSpace(string(bytes))
	}

	var gitcommit string = ""
	info, ok := debug.ReadBuildInfo()
	if ok {
		for _, setting := range info.Settings {
			if setting.Key == "vcs.revision" {
				gitcommit = setting.Value
				break

			}
		}
	}
	return "v" + versao + "- build (" + gitcommit + ")"

}
