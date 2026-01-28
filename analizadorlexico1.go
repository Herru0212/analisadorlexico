package main

import (
	"fmt"
	"html/template"
	"net/http"
	"regexp"
	"unicode"
)

// Token representa la unidad mínima de información
type Token struct {
	Lexema string
	Tipo   string
}

// Función para analizar la cadena de entrada
func analizar(input string) []Token {
	var tokens []Token
	// Expresión regular para separar números, palabras y operadores
	re := regexp.MustCompile(`[a-zA-Z]+|[0-9]+|[\+\-\*/=]`)
	matches := re.FindAllString(input, -1)

	for _, m := range matches {
		var tipo string
		first := rune(m[0])

		switch {
		case m == "+":
			tipo = "Suma"
		case m == "-":
			tipo = "Resta"
		case m == "*":
			tipo = "Multiplicación"
		case m == "/":
			tipo = "División"
		case m == "=":
			tipo = "Igual"
		case unicode.IsDigit(first):
			tipo = "Número"
		// Regla: una sola letra minúscula es Variable
		case len(m) == 1 && unicode.IsLower(first):
			tipo = "Variable"
		// Regla: dos o más minúsculas o cualquier mezcla con mayúsculas es Identificador
		case len(m) >= 1:
			tipo = "Identificador"
		default:
			tipo = "Desconocido"
		}
		tokens = append(tokens, Token{Lexema: m, Tipo: tipo})
	}
	return tokens
}

func handler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		t, _ := template.New("web").Parse(htmlPlantilla)
		t.Execute(w, nil)
		return
	}

	entrada := r.FormValue("codigo")
	tokens := analizar(entrada)

	t, _ := template.New("web").Parse(htmlPlantilla)
	t.Execute(w, struct {
		Tokens []Token
		Input  string
	}{Tokens: tokens, Input: entrada})
}

func main() {
	http.HandleFunc("/", handler)
	fmt.Println("Servidor iniciado en http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

// Plantilla HTML básica
const htmlPlantilla = `
<!DOCTYPE html>
<html>
<head><title>Analizador Léxico</title></head>
<body>
    <h2>Analizador Léxico en Go</h2>
    <form method="POST">
        <textarea name="codigo" rows="5" cols="40">{{.Input}}</textarea><br>
        <button type="submit">Analizar</button>
    </form>
    {{if .Tokens}}
    <table border="1">
        <tr><th>Lexema</th><th>Token (Tipo)</th></tr>
        {{range .Tokens}}
        <tr><td>{{.Lexema}}</td><td>{{.Tipo}}</td></tr>
        {{end}}
    </table>
    {{end}}
</body>
</html>`
