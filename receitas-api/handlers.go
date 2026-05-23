package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
)

// handleReceitas é o handler principal que roteia as requisições para /receitas*.
func handleReceitas(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	parts := strings.Split(strings.Trim(path, "/"), "/")

	// Remove partes vazias no início
	for i := 0; i < len(parts) && parts[i] == ""; i++ {
		parts = parts[i+1:]
	}

	if len(parts) == 1 && parts[0] == "receitas" {
		// POST /receitas ou GET /receitas
		switch r.Method {
		case http.MethodGet:
			listarTodas(w, r)
		case http.MethodPost:
			criarReceita(w, r)
		default:
			enviarErro("Método não permitido", http.StatusMethodNotAllowed, w, r)
		}
		return
	}

	if len(parts) == 2 && parts[0] == "receitas" {
		// Pode ser /receitas/busca ou /receitas/{id}
		if parts[1] == "busca" && r.Method == http.MethodGet {
			nome := r.URL.Query().Get("nome")
			buscarPorNome(nome, w, r)
			return
		}

		// Tenta parse como ID para /receitas/{id}
		id, err := strconv.Atoi(parts[1])
		if err != nil {
			enviarErro("ID inválido", http.StatusBadRequest, w, r)
			return
		}
		switch r.Method {
		case http.MethodGet:
			obterPorID(id, w, r)
		case http.MethodPut:
			atualizarReceita(id, w, r)
		case http.MethodDelete:
			deletarReceita(id, w, r)
		default:
			enviarErro("Método não permitido", http.StatusMethodNotAllowed, w, r)
		}
		return
	}

	if len(parts) == 3 && parts[0] == "receitas" && parts[1] == "categoria" {
		// GET /receitas/categoria/{categoria}
		if r.Method == http.MethodGet {
			categoria := parts[2]
			obterPorCategoria(categoria, w, r)
			return
		}
		enviarErro("Método não permitido", http.StatusMethodNotAllowed, w, r)
		return
	}

	http.NotFound(w, r)
}

// Funções auxiliares

func enviarJSON(data interface{}, codigo int, w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(codigo)
	if codigo != http.StatusNoContent {
		json.NewEncoder(w).Encode(data)
	}
}

func enviarErro(msg string, codigo int, w http.ResponseWriter, r *http.Request) {
	enviarJSON(map[string]string{"error": msg}, codigo, w, r)
}

// listarTodas retorna todas as receitas.
func listarTodas(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	data := make([]Receita, len(receitas))
	copy(data, receitas)
	mu.Unlock()
	enviarJSON(data, http.StatusOK, w, r)
}

// criarReceita cria uma nova receita.
func criarReceita(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		enviarErro("Erro ao ler o corpo da requisição", http.StatusBadRequest, w, r)
		return
	}

	var rec Receita
	if err := json.Unmarshal(body, &rec); err != nil {
		enviarErro("JSON inválido", http.StatusBadRequest, w, r)
		return
	}

	// Validações
	if rec.Nome == "" || rec.Ingredientes == "" || rec.ModoPreparo == "" {
		enviarErro("Nome, ingredientes e modo de preparo são obrigatórios", http.StatusBadRequest, w, r)
		return
	}
	if rec.TempoPreparo <= 0 || rec.Porcoes <= 0 {
		enviarErro("Tempo de preparo e porções devem ser maiores que zero", http.StatusBadRequest, w, r)
		return
	}
	if rec.Categoria != "almoco" && rec.Categoria != "sobremesa" && rec.Categoria != "lanche" {
		enviarErro("Categoria inválida. Use: almoco, sobremesa ou lanche", http.StatusBadRequest, w, r)
		return
	}

	mu.Lock()
	rec.ID = nextID
	nextID++
	receitas = append(receitas, rec)
	mu.Unlock()

	enviarJSON(rec, http.StatusCreated, w, r)
}

// obterPorID retorna uma receita por ID.
func obterPorID(id int, w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	for _, rec := range receitas {
		if rec.ID == id {
			mu.Unlock()
			enviarJSON(rec, http.StatusOK, w, r)
			return
		}
	}
	mu.Unlock()
	enviarErro("Receita não encontrada", http.StatusNotFound, w, r)
}

// atualizarReceita atualiza uma receita por ID.
func atualizarReceita(id int, w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		enviarErro("Erro ao ler o corpo da requisição", http.StatusBadRequest, w, r)
		return
	}

	var rec Receita
	if err := json.Unmarshal(body, &rec); err != nil {
		enviarErro("JSON inválido", http.StatusBadRequest, w, r)
		return
	}

	rec.ID = id // Garante que o ID não seja alterado

	// Mesmas validações do POST
	if rec.Nome == "" || rec.Ingredientes == "" || rec.ModoPreparo == "" {
		enviarErro("Nome, ingredientes e modo de preparo são obrigatórios", http.StatusBadRequest, w, r)
		return
	}
	if rec.TempoPreparo <= 0 || rec.Porcoes <= 0 {
		enviarErro("Tempo de preparo e porções devem ser maiores que zero", http.StatusBadRequest, w, r)
		return
	}
	if rec.Categoria != "almoco" && rec.Categoria != "sobremesa" && rec.Categoria != "lanche" {
		enviarErro("Categoria inválida. Use: almoco, sobremesa ou lanche", http.StatusBadRequest, w, r)
		return
	}

	mu.Lock()
	for i := range receitas {
		if receitas[i].ID == id {
			receitas[i] = rec
			mu.Unlock()
			enviarJSON(rec, http.StatusOK, w, r)
			return
		}
	}
	mu.Unlock()
	enviarErro("Receita não encontrada", http.StatusNotFound, w, r)
}

// deletarReceita remove uma receita por ID.
func deletarReceita(id int, w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	for i := range receitas {
		if receitas[i].ID == id {
			receitas = append(receitas[:i], receitas[i+1:]...)
			mu.Unlock()
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	mu.Unlock()
	enviarErro("Receita não encontrada", http.StatusNotFound, w, r)
}

// buscarPorNome busca receitas pelo nome (contém, case insensitive).
func buscarPorNome(nome string, w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	var res []Receita
	lowerNome := strings.ToLower(nome)
	for _, rec := range receitas {
		if strings.Contains(strings.ToLower(rec.Nome), lowerNome) {
			res = append(res, rec)
		}
	}
	mu.Unlock()
	enviarJSON(res, http.StatusOK, w, r)
}

// obterPorCategoria retorna receitas por categoria exata.
func obterPorCategoria(categoria string, w http.ResponseWriter, r *http.Request) {
	if categoria == "" {
		enviarErro("Categoria é obrigatória", http.StatusBadRequest, w, r)
		return
	}
	mu.Lock()
	var res []Receita
	for _, rec := range receitas {
		if rec.Categoria == categoria {
			res = append(res, rec)
		}
	}
	mu.Unlock()
	enviarJSON(res, http.StatusOK, w, r)
}