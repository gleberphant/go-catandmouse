package fases

import (
	"fmt"
	"log"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/entidades"
	"github.com/gleberphant/go-cat-and-mouse/internal/mapas"
	"github.com/gleberphant/go-cat-and-mouse/internal/sprites"
)

type Fase struct {
	mapa     mapas.Mapa
	inimigos []*entidades.Inimigo
	itens    []*entidades.Item
	atlas    *sprites.Atlas
	//mapset   *rl.Texture2D
}

func NovaFase() *Fase {

	return &Fase{
		mapa:     mapas.Mapa{},
		inimigos: make([]*entidades.Inimigo, 0, 10),
		itens:    make([]*entidades.Item, 0, 10),
	}
}

func (f *Fase) Carregar(nivel int, atlas *sprites.Atlas) error {

	f.atlas = atlas
	// carregar maptile

	f.mapa.Descarregar()

	if err := f.mapa.Carregar("./recursos/mapas/map02.tmj"); err != nil {
		return fmt.Errorf("error %w", err)
	}

	// carregar itens e inimigos
	listaPosicoes := carregarDadosFase(nivel)
	var box rl.Rectangle
	for _, posicao := range listaPosicoes.Inimigos {

		//realocar caso a posição nao seja valida

		log.Printf("posicionando inimigo para %f %f", box.X, box.Y)
		f.AdicionarInimigo(
			entidades.NovoInimigo(
				rl.Rectangle{X: posicao.X, Y: posicao.Y, Width: 64, Height: 64},
				f.atlas,
			),
		)
	}

	for _, posicao := range listaPosicoes.Itens {
		// verifica se olocal não esta fora do mapa

		log.Printf("posicionando item em %f %f", box.X, box.Y)
		f.AdicionarItem(
			entidades.NovoItem(
				rl.Rectangle{X: posicao.X, Y: posicao.Y, Width: 32, Height: 32},
				f.atlas,
			),
		)
	}
	return nil
}

func (f *Fase) PegarPosicaoValida(box rl.Rectangle) rl.Rectangle {
	return f.mapa.PegarPosicaoValida(box)
}

// limpar dados da fase
func (f *Fase) DescarregarFase() {
	f.mapa.Descarregar()

	clear(f.inimigos)
	clear(f.itens)
	f.inimigos = nil
	f.itens = nil

}

func (f *Fase) NumInimigos() int {
	return len(f.inimigos)
}

func (f *Fase) NumItens() int {
	return len(f.itens)
}
func (f *Fase) AdicionarInimigo(inimigo *entidades.Inimigo) {
	inimigo.Box = f.PegarPosicaoValida(inimigo.Box)
	f.inimigos = append(f.inimigos, inimigo)

}

func (f *Fase) AdicionarItem(item *entidades.Item) {
	item.Box = f.PegarPosicaoValida(item.Box)
	f.itens = append(f.itens, item)

}

func (f *Fase) checarColisoesEntidades[T entidades.IColidivel](lista []T, ator *entidades.Personagem) bool {
	var colisao bool = false
	for i := range lista {

		if lista[i].ChecarColisao(ator) {
			lista[i].Reacao(ator)
			colisao = true
		}

	}
	return colisao
}

func (f *Fase) ChecarColisoes(ator *entidades.Jogador) {

	f.checarColisoesEntidades(f.inimigos, &ator.Personagem)
	f.checarColisoesEntidades(f.itens, &ator.Personagem)

	// checar colisoes dos inimigos com o mapa
	for i := range f.inimigos {
		if f.mapa.ChecarColisao(f.inimigos[i].Box) {
			f.inimigos[i].DesfazerMovimento()
		}
	}

	// checar colisoes com o mapa

	if f.mapa.ChecarColisao(ator.Box) {
		ator.DesfazerMovimento()

	}

}

func (f *Fase) Controle(alvo *entidades.Jogador) {
	for i := len(f.inimigos) - 1; i >= 0; i-- {

		f.inimigos[i].ControleIA(alvo)

	}

}

// atualizar tanto item quanto inimigos
func (f *Fase) atualizarEntidades[T entidades.IAtualizavel](lista *[]T, dt float32) {

	//uma slice é só um cabeçalho de 24 bytes (3 registradores: ponteiro para o array, len e cap). O array com os elementos nunca é copiado
	s := *lista

	for i := len(s) - 1; i >= 0; i-- {
		s[i].Atualizar(dt)

		if s[i].EstaMorto() {
			ultimo := len(s) - 1
			s[i] = s[ultimo]
			var zero T
			s[ultimo] = zero
			s = s[:ultimo]
		}
	}

	// como itens foram removidos é preciso atualizar o  cabeçalho do slice
	*lista = s
}
func (f *Fase) Atualizar(dt float32) {

	f.atualizarEntidades(&f.inimigos, dt)
	f.atualizarEntidades(&f.itens, dt)

}

func (f *Fase) desenharEntidades[T entidades.IDesenho](lista []T, camRect rl.Rectangle, centroVisao rl.Vector2, raioVisao float32) {

	for i := range lista {

		pos := lista[i].Posicao()

		//	//verifica se esta fora do campo de visão da camera ; fora da camera; não desenha
		//if !rl.CheckCollisionPointRec(pos, camRect) {
		//		// rl.DrawCircleLines(int32(pos.X), int32(pos.Y), 8, rl.Gray) // vulto para teste
		//		continue
		//	}

		//verifica agora se esta dentro da visão do jogador; senao desenha o vulto apenas
		if !rl.CheckCollisionCircles(centroVisao, raioVisao, pos, 16) {
			lista[i].Sombra()
			continue

		}

		// se dentro da camera  e do campo visão do jogador desenha normel e continua loop
		lista[i].Desenhar()

	}

}

func (f *Fase) Desenhar(camera rl.Camera2D, raioVisao float32) {

	f.mapa.Desenhar()

	camRect := rl.Rectangle{
		X:      camera.Target.X - camera.Offset.X,
		Y:      camera.Target.Y - camera.Offset.Y,
		Width:  camera.Offset.X * 2,
		Height: camera.Offset.Y * 2,
	}

	centroVisao := rl.Vector2{
		X: camera.Target.X,
		Y: camera.Target.Y,
	}

	f.desenharEntidades(f.itens, camRect, centroVisao, raioVisao)
	f.desenharEntidades(f.inimigos, camRect, centroVisao, raioVisao)

}

func (f *Fase) DebugMatarTodosItens() {
	for i := range f.itens {
		f.itens[i].Morto = true
	}
}

func (f *Fase) DebugMatarTodosInimigos() {
	for i := range f.inimigos {
		f.inimigos[i].Morto = true
	}
}
