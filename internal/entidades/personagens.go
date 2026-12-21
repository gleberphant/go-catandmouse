package entidades

import (
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/config"
	"github.com/gleberphant/go-cat-and-mouse/internal/sprites"
)

type Personagem struct {
	Objeto
	acao            AcaoTipo
	RaioVisao       float32
	Direcao         rl.Vector2
	AnguloDirecao   float64
	Velocidade      float32
	posicaoAnterior rl.Vector2

	Vidas int
	dano  int

	Efeitos  []Efeitos
	animacao sprites.Animacao
}

func NovoPersonagem(
	box rl.Rectangle,
	velocidade float32,
	raiovisao float32,
	cor rl.Color,
	sprite string,
	atlas *sprites.Atlas,
) Personagem {

	return Personagem{
		Objeto:          NovoObjeto(box, cor, sprite, atlas),
		posicaoAnterior: rl.Vector2{X: box.X, Y: box.Y},
		Vidas:           3,
		RaioVisao:       raiovisao,
		Velocidade:      velocidade,
		dano:            1,
		Efeitos: []Efeitos{
			INVENCIVEL: {Tempo: -1, Cor: rl.Yellow},
			FOME:       {Tempo: 100, Cor: rl.Red},
			FRACO:      {Tempo: -1, Cor: rl.White},
			ARMADURA:   {Tempo: -1, Cor: rl.Blue},
		},

		animacao: sprites.NovaAnimacao(sprite),
	}
}

// metodos da interface PERSONAGEM
func (o *Personagem) SofrerDano(dano int) {
	if o.Efeitos[INVENCIVEL].Tempo > 0 {
		return
	}
	o.Vidas = max(0, o.Vidas-dano)

	o.Efeitos[INVENCIVEL].Tempo = 2.0

}

func (o *Personagem) Comer(calorias float32) {

	o.Efeitos[FOME].Tempo = max(0, min(o.Efeitos[FOME].Tempo+calorias, 100))

}

func (o *Personagem) GanharVida() {
	o.Vidas = min(o.Vidas+1, 10)
}
func (o *Personagem) GanharPonto() {}

func (o *Personagem) Reacao(alvo *Personagem) {}
func (o *Personagem) Controle(direcao Direcao) {

	switch direcao {
	case CIMA:
		o.Direcao.Y -= 1

	case BAIXO:
		o.Direcao.Y += 1

	case ESQUERDA:
		o.Direcao.X -= 1

	case DIREITA:
		o.Direcao.X += 1

	default:
		o.acao = PARADO
	}

	if o.Direcao.X != 0 || o.Direcao.Y != 0 {
		o.acao = ANDAR
	}
}

// sobrescreve metodos da base
func (o *Personagem) SetPosicao(posX float32, posY float32) {
	o.Objeto.SetPosicao(posX, posY)
	o.posicaoAnterior.X = o.Box.X
	o.posicaoAnterior.Y = o.Box.Y
}

func (o *Personagem) DesfazerMovimento() {
	o.Box.X = o.posicaoAnterior.X
	o.Box.Y = o.posicaoAnterior.Y
}
func (o *Personagem) Atualizar(frameTime float32) {

	if o.Vidas < 1 {
		o.Morto = true
		return
	}

	// diminuir o coold down de todos estados. e remover quando chegar a zero
	for t := range o.Efeitos {

		switch EstadoTipo(t) {
		// FOME REDUZ POR GASTO CALÓRICO
		case FOME:
			var gastoCalorico float32 = 1
			if o.acao == ANDAR || o.acao == CORRER {
				gastoCalorico += 2.2
			}
			o.Efeitos[FOME].Tempo = max(
				0,
				o.Efeitos[FOME].Tempo-(gastoCalorico*frameTime),
			)
		// DEMAIS ESTADOS REDUZEM POR TEMPO
		default:
			if o.Efeitos[t].Tempo > 0 {
				o.Efeitos[t].Tempo -= 1 * frameTime
			}
		}
	}

	// movimentar
	if (o.acao == ANDAR || o.acao == CORRER) && (o.Direcao.X != 0 || o.Direcao.Y != 0) {

		o.AnguloDirecao = math.Atan2(float64(o.Direcao.X), float64(o.Direcao.Y))

		// calcula angulo direção
		o.posicaoAnterior.X = o.Box.X
		o.posicaoAnterior.Y = o.Box.Y

		//cacula velocidade em cada eixo
		velocidade := o.Velocidade

		if o.Efeitos[FOME].Tempo < 80 {
			velocidade += 100 - o.Efeitos[FOME].Tempo + 1
		}

		o.Box.X += velocidade * float32(math.Sin(o.AnguloDirecao)) * frameTime
		o.Box.Y += velocidade * float32(math.Cos(o.AnguloDirecao)) * frameTime

		o.Direcao.X = 0
		o.Direcao.Y = 0

	}

	o.animacao.DefinirAcao(o.acao.String())
	o.animacao.AtualizarFrame(frameTime)
	o.acao = PARADO

}

func (o *Personagem) Desenhar() {

	o.DesenharSombra()
	atlas := o.atlas

	frame, ok := atlas.AtlasDados.Frames[o.animacao.ChaveAtlas()]

	if !ok {
		o.animacao.FrameNum = 0
		frame = atlas.AtlasDados.Frames[o.animacao.ChaveAtlas()]
	}

	var origin = rl.Vector2{
		X: frame.Frame.W / 2,
		Y: frame.Frame.H / 3,
	}

	var dest = rl.Rectangle{
		X:      o.Box.X,
		Y:      o.Box.Y,
		Width:  frame.Frame.W,
		Height: frame.Frame.H,
	}

	o.Box.Width = frame.Frame.W / 2
	o.Box.Height = frame.Frame.H / 2

	rl.DrawTexturePro(
		*atlas.AtlasTextura,
		rl.Rectangle{X: frame.Frame.X, Y: frame.Frame.Y, Width: frame.Frame.W, Height: frame.Frame.H}, //source,
		dest,   //dest
		origin, //origin
		-float32(o.AnguloDirecao*rl.Rad2deg)-180, //rotatior float
		rl.White, //tint
	)

	o.desenhaEfeitos()

	// debug

	//desenha area de colisão

	if config.GC.Debug {
		areaColisao := o.AreaColisao()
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

}

func (o *Personagem) DesenharSombra() {

	// sombra do personagem; serve para demarcar area de colisao tb
	rl.DrawCircle(
		o.Box.ToInt32().X,
		o.Box.ToInt32().Y,
		o.Box.Width,
		rl.Gray,
	)
}

// / desenha efeitos de status
func (o *Personagem) desenhaEfeitos() {

	var ordem int32 = 0

	for index, estado := range o.Efeitos {

		if estado.Tempo < 0 {
			continue
		}

		if EstadoTipo(index) == FOME && estado.Tempo > 80 {
			continue
		}

		// texto com nome do estado
		rl.DrawText(
			fmt.Sprintf("%s %02.02f", EstadoTipo(index), estado.Tempo),
			o.Box.ToInt32().X,
			o.Box.ToInt32().Y-64-(ordem*16),
			10,
			estado.Cor)

		//centroX := int32(o.Box.Width / 2)
		//centroY := int32(o.Box.Height / 2)

		// aura com cor  do estado
		rl.DrawCircleLines(
			o.Box.ToInt32().X,
			o.Box.ToInt32().Y,
			o.Box.Width+float32(6*ordem),
			estado.Cor)

		ordem++
	}
}
