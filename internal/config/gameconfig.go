package config

// configurar RAYLIB
var GC = GameConfig{
	LarguraTela: 1024,
	AlturaTela:  768,
	Debug:       true,
}

type GameConfig struct {
	LarguraTela int
	AlturaTela  int
	Debug       bool
}

type ProgressoJogo struct {
	Pontuacao  int
	NivelAtual int
}
