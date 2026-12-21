package mapas

import (
	"fmt"
	"path/filepath"

	rl "github.com/gen2brain/raylib-go/raylib"
	tm "github.com/gleberphant/go-carregar-tilemap"
	"github.com/gleberphant/go-cat-and-mouse/internal/config"
	"github.com/gleberphant/go-cat-and-mouse/internal/entidades"
)

type Mapa struct {
	Tilemap                tm.TilemapJSON
	textura                *rl.Texture2D
	tilesize               int
	MaxX, MaxY, MinX, MinY float32
	TileAtivo              struct {
		Col int
		Row int
	}
}

func NovoMapa(arquivo string) (*Mapa, error) {
	mapa := &Mapa{}
	err := mapa.Carregar(arquivo)
	if err != nil {
		return nil, fmt.Errorf("Error leitura tilemap: %w", err)
	}
	return mapa, nil
}

func (m *Mapa) Carregar(arquivo string) error {

	rl.TraceLog(rl.LogInfo, "Carrando maptile")

	err := m.Tilemap.Load(arquivo)

	if err != nil {
		return fmt.Errorf("Error leitura tilemap: %w", err)
	}

	dir := filepath.Dir(arquivo)
	textura := rl.LoadTexture(filepath.Join(dir, m.Tilemap.Tilesets[0].Json.Image))
	m.textura = &textura

	m.tilesize = 64

	m.MaxX = float32(m.Tilemap.Cols * m.tilesize)
	m.MinX = float32(m.tilesize)

	m.MaxY = float32(m.Tilemap.Rows * m.tilesize)
	m.MinY = float32(m.tilesize)

	return nil
}
func (m *Mapa) Descarregar() {
	if m.textura != nil {
		rl.UnloadTexture(*m.textura)
	}
}

func (m *Mapa) PegarListaItens() []entidades.Objeto {

	var lista []entidades.Objeto

	for _, layer := range m.Tilemap.Layer {
		if layer.Type != "objectgroup" {
			continue
		}

		for _, obj := range layer.Objects {

			//srcX := float32((obj.Gid - m.tilemap.Tilesets[1].Firstgid) % int(m.tilesets[1].Columns) * m.tilesets[1].Tilewidth)
			//srcY := float32((obj.Gid - m.tilemap.Tilesets[1].Firstgid) / int(m.tilesets[1].Columns) * m.tilesets[1].Tileheight)

			novoObjeto := entidades.NovoObjeto(
				rl.Rectangle{
					X:      float32(obj.X),
					Y:      float32(obj.Y),
					Width:  float32(obj.Width / 2),
					Height: float32(obj.Height / 2),
				},
				rl.White,
				"hub/estrela",
				nil)
			lista = append(lista, novoObjeto)

		}

	}
	return lista
}

func (m *Mapa) ChecarColisao(box rl.Rectangle) bool {

	// verifica se está dentro do mapa/ se for a borda do mapa colide
	if box.X < m.MinX || box.X > m.MaxX || box.Y < m.MinY || box.Y > m.MaxY {

		return true
	}

	// procura layer muro
	for _, layer := range m.Tilemap.Layer {

		if layer.Name != "muros" {
			continue
		}

		// pega coluna e linha dentro da matriz do tilemap

		col := int(box.X / float32(m.tilesize))
		row := int(box.Y / float32(m.tilesize))
		index := (row * layer.Width) + col

		m.TileAtivo.Col = col
		m.TileAtivo.Row = row

		// se valor for zero então não há muro; vazio não tem colisão
		if layer.Data[index] == 0 {
			return false
		}

		// se diferente de zero então há objeto,

		//checar colisao com o objeto

		return true
		// return rl.CheckCollisionCircles(
		// 	rl.Vector2{X: box.X, Y: box.Y}, // alvo
		// 	float32(m.tilesize/2),
		// 	rl.Vector2{X: float32(col*m.tilesize + m.tilesize), Y: float32(row*m.tilesize + m.tilesize)}, // muro col
		// 	float32(m.tilesize/2),
		// )

	}

	return false
}
func (m *Mapa) PegarPosicaoValida(box rl.Rectangle) rl.Rectangle {

	for m.ChecarColisao(box) {

		box.X = float32(rl.GetRandomValue(int32(m.MinX), int32(m.MaxX)))
		box.Y = float32(rl.GetRandomValue(int32(m.MinY), int32(m.MaxY)))

	}
	return box
}
func (m *Mapa) Desenhar() {

	var srcX, srcY, destX, destY float32
	tileset := m.Tilemap.Tilesets[0].Json

	// interar sobre todo array de dados

	for _, layer := range m.Tilemap.Layer {

		if layer.Type != "tilelayer" {
			continue
		}

		for i, id := range layer.Data {

			if id == 0 {
				continue
			}

			srcX = float32((id - 1) % int(tileset.Columns) * tileset.Tilewidth)
			srcY = float32((id - 1) / int(tileset.Columns) * tileset.Tileheight)

			destX = float32((i % layer.Width) * m.tilesize)
			destY = float32((i / layer.Width) * m.tilesize)

			source := rl.Rectangle{
				X:      srcX,
				Y:      srcY,
				Width:  float32(tileset.Tilewidth),
				Height: float32(tileset.Tileheight)}

			dest := rl.Rectangle{
				X:      destX,
				Y:      destY,
				Width:  float32(m.tilesize),
				Height: float32(m.tilesize)}

			rl.DrawTexturePro(
				*m.textura,
				source,
				dest,
				rl.Vector2{X: 0, Y: 0},
				0,
				rl.White)

			// debug

			//rl.DrawText(strconv.Itoa(id), int32(destX), int32(destY), 10, rl.Yellow)
			if config.GC.Debug {
				rl.DrawRectangleLines(
					dest.ToInt32().X,
					dest.ToInt32().Y,
					dest.ToInt32().Width,
					dest.ToInt32().Height,
					rl.Lime)

				rl.DrawCircleLines(
					dest.ToInt32().X,
					dest.ToInt32().Y,
					2,
					rl.Red)
			}

		}

		//desenha ativo para fins de debug
		if config.GC.Debug {
			rl.DrawRectangle(
				int32(m.TileAtivo.Col*m.tilesize),
				int32(m.TileAtivo.Row*m.tilesize),
				int32(m.tilesize),
				int32(m.tilesize),
				rl.Red)

			// coordeanda do tile ativo
			rl.DrawCircle(
				int32(m.TileAtivo.Col*m.tilesize),
				int32(m.TileAtivo.Row*m.tilesize),
				2,
				rl.Orange)

		}
	}

}
