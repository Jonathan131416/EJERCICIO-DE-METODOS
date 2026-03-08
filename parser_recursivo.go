package main

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"unicode"
)

// =====================================================
// GRAMÁTICA:
//   expr   → term expr'
//   expr'  → '+' term expr' | '-' term expr' | ε
//   term   → factor term'
//   term'  → '*' factor term' | '/' factor term' | ε
//   factor → '(' expr ')' | NUMBER
//
// Parser DESCENDENTE PREDICTIVO RECURSIVO
// =====================================================

type TokenType string

const (
	NUMBER TokenType = "NUMBER"
	PLUS   TokenType = "PLUS"
	MINUS  TokenType = "MINUS"
	TIMES  TokenType = "TIMES"
	DIV    TokenType = "DIV"
	LPAREN TokenType = "LPAREN"
	RPAREN TokenType = "RPAREN"
	EOF    TokenType = "EOF"
)

type Token struct {
	Type  TokenType
	Value string
}

type Lexer struct {
	input []rune
	pos   int
}

func NewLexer(input string) *Lexer {
	return &Lexer{input: []rune(strings.TrimSpace(input))}
}

func (l *Lexer) skipSpaces() {
	for l.pos < len(l.input) && unicode.IsSpace(l.input[l.pos]) {
		l.pos++
	}
}

func (l *Lexer) NextToken() Token {
	l.skipSpaces()
	if l.pos >= len(l.input) {
		return Token{EOF, ""}
	}
	ch := l.input[l.pos]
	switch {
	case unicode.IsDigit(ch):
		start := l.pos
		for l.pos < len(l.input) && unicode.IsDigit(l.input[l.pos]) {
			l.pos++
		}
		return Token{NUMBER, string(l.input[start:l.pos])}
	case ch == '+':
		l.pos++; return Token{PLUS, "+"}
	case ch == '-':
		l.pos++; return Token{MINUS, "-"}
	case ch == '*':
		l.pos++; return Token{TIMES, "*"}
	case ch == '/':
		l.pos++; return Token{DIV, "/"}
	case ch == '(':
		l.pos++; return Token{LPAREN, "("}
	case ch == ')':
		l.pos++; return Token{RPAREN, ")"}
	}
	panic(fmt.Sprintf("carácter inesperado: %c", ch))
}

type Parser struct {
	lexer   *Lexer
	current Token
	trace   []string
}

func NewParser(input string) *Parser {
	p := &Parser{lexer: NewLexer(input)}
	p.current = p.lexer.NextToken()
	return p
}

func (p *Parser) log(msg string) {
	p.trace = append(p.trace, msg)
}

func (p *Parser) consume(t TokenType) {
	if p.current.Type != t {
		panic(fmt.Sprintf("error sintáctico: se esperaba %s, se encontró %s (%q)", t, p.current.Type, p.current.Value))
	}
	p.current = p.lexer.NextToken()
}

func (p *Parser) expr() float64 {
	p.log("→ expr")
	val := p.term()
	return p.exprPrime(val)
}

func (p *Parser) exprPrime(left float64) float64 {
	p.log("→ expr'")
	switch p.current.Type {
	case PLUS:
		p.consume(PLUS)
		right := p.term()
		return p.exprPrime(left + right)
	case MINUS:
		p.consume(MINUS)
		right := p.term()
		return p.exprPrime(left - right)
	}
	return left
}

func (p *Parser) term() float64 {
	p.log("→ term")
	val := p.factor()
	return p.termPrime(val)
}

func (p *Parser) termPrime(left float64) float64 {
	p.log("→ term'")
	switch p.current.Type {
	case TIMES:
		p.consume(TIMES)
		right := p.factor()
		return p.termPrime(left * right)
	case DIV:
		p.consume(DIV)
		right := p.factor()
		return p.termPrime(left / right)
	}
	return left
}

func (p *Parser) factor() float64 {
	p.log("→ factor")
	if p.current.Type == LPAREN {
		p.consume(LPAREN)
		val := p.expr()
		p.consume(RPAREN)
		return val
	}
	numStr := p.current.Value
	p.consume(NUMBER)
	num, _ := strconv.ParseFloat(numStr, 64)
	return num
}

// =====================================================
// SERVIDOR HTTP
// =====================================================

const htmlPage = `<!DOCTYPE html>
<html lang="es">
<head>
<meta charset="UTF-8">
<title>Parser Descendente Recursivo</title>
<style>
  * { box-sizing: border-box; margin: 0; padding: 0; }
  body { font-family: 'Courier New', monospace; background: #0f0f1a; color: #e0e0ff; min-height: 100vh; padding: 40px 20px; }
  h1 { text-align: center; color: #7eb8ff; font-size: 1.6em; margin-bottom: 6px; }
  .subtitle { text-align: center; color: #888; font-size: 0.9em; margin-bottom: 30px; }
  .container { max-width: 700px; margin: 0 auto; }
  .card { background: #1a1a2e; border: 1px solid #2a2a4a; border-radius: 12px; padding: 24px; margin-bottom: 20px; }
  label { display: block; color: #aaa; font-size: 0.85em; margin-bottom: 8px; }
  .input-row { display: flex; gap: 10px; }
  input[type=text] { flex: 1; padding: 12px 16px; background: #0f0f1a; border: 1px solid #3a3a6a; border-radius: 8px; color: #e0e0ff; font-family: 'Courier New', monospace; font-size: 1em; outline: none; }
  input[type=text]:focus { border-color: #7eb8ff; }
  button { padding: 12px 24px; background: #3a6aff; border: none; border-radius: 8px; color: white; font-size: 1em; cursor: pointer; transition: background 0.2s; }
  button:hover { background: #5a8aff; }
  .examples { display: flex; flex-wrap: wrap; gap: 8px; margin-top: 12px; }
  .example-btn { padding: 6px 12px; background: #1e2a4a; border: 1px solid #3a4a7a; border-radius: 6px; color: #aac4ff; font-size: 0.85em; cursor: pointer; transition: all 0.2s; }
  .example-btn:hover { background: #2a3a6a; border-color: #7eb8ff; }
  .result-box { background: #0f0f1a; border-radius: 8px; padding: 20px; }
  .result-value { font-size: 2em; color: #7eb8ff; font-weight: bold; margin-bottom: 16px; }
  .trace-title { color: #888; font-size: 0.8em; margin-bottom: 8px; text-transform: uppercase; letter-spacing: 1px; }
  .trace { max-height: 200px; overflow-y: auto; }
  .trace-line { padding: 3px 0; color: #5a9a6a; font-size: 0.9em; border-bottom: 1px solid #1a2a1a; }
  .error { color: #ff6b6b; background: #2a1a1a; border-radius: 6px; padding: 12px; }
  .tag { display: inline-block; padding: 2px 8px; background: #2a2a5a; border-radius: 4px; font-size: 0.75em; color: #7eb8ff; margin-bottom: 16px; }
</style>
</head>
<body>
<div class="container">
  <h1>Parser Descendente Predictivo Recursivo</h1>
  <p class="subtitle">Método sintáctico descendente — analiza expresiones aritméticas</p>

  <div class="card">
    <span class="tag">LL(1) · Recursivo · Directo</span>
    <label>Ingresa una expresión aritmética:</label>
    <div class="input-row">
      <input type="text" id="expr" placeholder="ej: 3 + 5 * (2 - 1)" onkeydown="if(event.key==='Enter') parse()">
      <button onclick="parse()">Analizar</button>
    </div>
    <div class="examples">
      <span class="example-btn" onclick="setExpr('3 + 5')">3 + 5</span>
      <span class="example-btn" onclick="setExpr('10 - 2 * 3')">10 - 2 * 3</span>
      <span class="example-btn" onclick="setExpr('(4 + 6) / 2')">(4 + 6) / 2</span>
      <span class="example-btn" onclick="setExpr('3 + 5 * (2 - 1)')">3 + 5 * (2 - 1)</span>
      <span class="example-btn" onclick="setExpr('100 / 4 / 5')">100 / 4 / 5</span>
    </div>
  </div>

  <div class="card" id="output" style="display:none"></div>
</div>

<script>
function setExpr(e) { document.getElementById('expr').value = e; parse(); }

async function parse() {
  const expr = document.getElementById('expr').value.trim();
  if (!expr) return;
  const res = await fetch('/parse?expr=' + encodeURIComponent(expr));
  const data = await res.json();
  const out = document.getElementById('output');
  out.style.display = 'block';
  if (data.error) {
    out.innerHTML = '<div class="error">⚠ ' + data.error + '</div>';
  } else {
    const lines = data.trace.map(l => '<div class="trace-line">' + l + '</div>').join('');
    out.innerHTML = '<div class="result-box">' +
      '<div class="result-value">= ' + data.result + '</div>' +
      '<div class="trace-title">Traza de derivación</div>' +
      '<div class="trace">' + lines + '</div>' +
      '</div>';
  }
}
</script>
</body>
</html>`

func parseHandler(w http.ResponseWriter, r *http.Request) {
	expr := r.URL.Query().Get("expr")
	w.Header().Set("Content-Type", "application/json")

	result, trace, err := runParser(expr)
	if err != nil {
		fmt.Fprintf(w, `{"error":%q}`, err.Error())
		return
	}
	traceJSON := `[`
	for i, t := range trace {
		if i > 0 { traceJSON += "," }
		traceJSON += fmt.Sprintf("%q", t)
	}
	traceJSON += `]`
	fmt.Fprintf(w, `{"result":"%.4g","trace":%s}`, result, traceJSON)
}

func runParser(expr string) (result float64, trace []string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()
	p := NewParser(expr)
	result = p.expr()
	trace = p.trace
	return
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, htmlPage)
}

func main() {
	port := "8081"
	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/parse", parseHandler)
	fmt.Printf("\n✓ Parser Descendente Recursivo corriendo en http://localhost:%s\n\n", port)
	http.ListenAndServe(":"+port, nil)
}
