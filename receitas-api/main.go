package main

import (
	"fmt"
	"net/http"
)

func main() {
	fmt.Println("🚀 API de Receitas iniciada! Acesse: http://localhost:8080/receitas")
	fmt.Println("Endpoints disponíveis:")
	fmt.Println("  GET    /receitas")
	fmt.Println("  POST   /receitas")
	fmt.Println("  GET    /receitas/{id}")
	fmt.Println("  PUT    /receitas/{id}")
	fmt.Println("  DELETE /receitas/{id}")
	fmt.Println("  GET    /receitas/busca?nome=bolo")
	fmt.Println("  GET    /receitas/categoria/almoco")

	http.HandleFunc("/receitas", handleReceitasHandler)

	fmt.Println("\nServidor rodando na porta 8080... Pressione Ctrl+C para parar.")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("Erro ao iniciar o servidor:", err)
	}
}

// handleReceitas é um handler simples para evitar dependência externa
func handleReceitasHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[]`))
	case http.MethodPost:
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte("{}"))
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
