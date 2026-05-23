package main

import "sync"

type Receita struct {
	ID          int    `json:"id"`
	Nome        string `json:"nome"`
	Ingredientes string `json:"ingredientes"`
	ModoPreparo string `json:"modoPreparo"`
	Categoria   string `json:"categoria"`
	TempoPreparo int   `json:"tempoPreparo"`
	Porcoes     int    `json:"porcoes"`
}

// Variáveis globais para armazenamento em memória.
var (
	receitas []Receita
	nextID   int
	mu       sync.Mutex
)

func init() {
	// Inicializa com alguns dados de exemplo.
	receitas = []Receita{
		{
			ID:          1,
			Nome:        "Arroz com Feijão",
			Ingredientes: "1 xícara de arroz, 1 xícara de feijão, sal a gosto, alho, cebola",
			ModoPreparo: "Cozinhe o feijão por 40 minutos. Refogue alho e cebola, adicione o arroz e o feijão cozido. Cozinhe por mais 20 minutos.",
			Categoria:   "almoco",
			TempoPreparo: 60,
			Porcoes:     4,
		},
		{
			ID:          2,
			Nome:        "Bolo de Chocolate",
			Ingredientes: "2 xícaras de farinha, 1 xícara de chocolate em pó, 3 ovos, 1 xícara de açúcar, 1/2 xícara de óleo, 1 colher de fermento",
			ModoPreparo: "Misture os ingredientes secos. Adicione os líquidos e os ovos. Asse a 180°C por 40 minutos.",
			Categoria:   "sobremesa",
			TempoPreparo: 50,
			Porcoes:     10,
		},
		{
			ID:          3,
			Nome:        "Sanduíche Natural",
			Ingredientes: "2 fatias de pão integral, queijo branco, presunto, alface, tomate",
			ModoPreparo: "Monte os ingredientes entre as fatias de pão.",
			Categoria:   "lanche",
			TempoPreparo: 5,
			Porcoes:     1,
		},
	}
	nextID = 4
}
