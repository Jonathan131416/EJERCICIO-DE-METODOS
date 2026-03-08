package main

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"unicode"
)

// =====================================================
// GRAMÁTICA LL(1) - Parser Descendente NO Recursivo
//   E → T E'  |  E' → + T E' | - T E' | ε
//   T → F T'  |  T' → * F T' | / F T' | ε
//   F → ( E ) | number | id
// Pila explícita + tabla LL(1) + evaluación semántica
// =====================================================

type TokenType string

const (
	NUMBER TokenType = "number"
	ID     TokenType = "id"
	PLUS   TokenType = "+"
	MINUS  TokenType = "-"
	TIMES  TokenType = "*"
	DIV    TokenType = "/"
	LPAREN TokenType = "("
	RPAREN TokenType = ")"
	EOF    TokenType = "$"
)

type Token struct{ Type TokenType; Value string }
type Lexer struct{ input []rune; pos int }

func NewLexer(input string) *Lexer { return &Lexer{input: []rune(strings.TrimSpace(input))} }
func (l *Lexer) skip() {
	for l.pos < len(l.input) && unicode.IsSpace(l.input[l.pos]) { l.pos++ }
}
func (l *Lexer) NextToken() Token {
	l.skip()
	if l.pos >= len(l.input) { return Token{EOF, "$"} }
	ch := l.input[l.pos]
	switch {
	case unicode.IsDigit(ch) || (ch == '.' && l.pos+1 < len(l.input) && unicode.IsDigit(l.input[l.pos+1])):
		s := l.pos
		for l.pos < len(l.input) && (unicode.IsDigit(l.input[l.pos]) || l.input[l.pos] == '.') { l.pos++ }
		return Token{NUMBER, string(l.input[s:l.pos])}
	case unicode.IsLetter(ch):
		s := l.pos
		for l.pos < len(l.input) && (unicode.IsLetter(l.input[l.pos]) || unicode.IsDigit(l.input[l.pos])) { l.pos++ }
		return Token{ID, string(l.input[s:l.pos])}
	case ch == '+': l.pos++; return Token{PLUS, "+"}
	case ch == '-': l.pos++; return Token{MINUS, "-"}
	case ch == '*': l.pos++; return Token{TIMES, "*"}
	case ch == '/': l.pos++; return Token{DIV, "/"}
	case ch == '(': l.pos++; return Token{LPAREN, "("}
	case ch == ')': l.pos++; return Token{RPAREN, ")"}
	}
	panic(fmt.Sprintf("símbolo no reconocido: '%c'", ch))
}

const (NT_E="E"; NT_EP="E'"; NT_T="T"; NT_TP="T'"; NT_F="F")
func isNT(s string) bool { return s==NT_E||s==NT_EP||s==NT_T||s==NT_TP||s==NT_F }

var table = map[string]map[string][]string{
	NT_E:  {"number":{NT_T,NT_EP}, "id":{NT_T,NT_EP}, "(":{NT_T,NT_EP}},
	NT_EP: {"+":{"+",NT_T,NT_EP}, "-":{"-",NT_T,NT_EP}, ")":{}, "$":{}},
	NT_T:  {"number":{NT_F,NT_TP}, "id":{NT_F,NT_TP}, "(":{NT_F,NT_TP}},
	NT_TP: {"*":{"*",NT_F,NT_TP}, "/":{"/" ,NT_F,NT_TP}, "+":{}, "-":{}, ")":{}, "$":{}},
	NT_F:  {"number":{"number"}, "id":{"id"}, "(":{"(",NT_E,")"}},
}

func prodDesc(nt, sym string, prod []string) string {
	switch {
	case nt==NT_E:  return "E → T E': derivamos un término T y luego el resto de suma/resta E'"
	case nt==NT_EP && sym=="+": return "Lookahead '+' → E' aplica producción de suma"
	case nt==NT_EP && sym=="-": return "Lookahead '-' → E' aplica producción de resta"
	case nt==NT_EP && len(prod)==0: return fmt.Sprintf("Lookahead '%s' → E' produce ε, fin del nivel de suma/resta", sym)
	case nt==NT_T:  return "T → F T': derivamos un factor F y luego el resto de mult/div T'"
	case nt==NT_TP && sym=="*": return "Lookahead '*' → T' aplica producción de multiplicación"
	case nt==NT_TP && sym=="/": return "Lookahead '/' → T' aplica producción de división"
	case nt==NT_TP && len(prod)==0: return fmt.Sprintf("Lookahead '%s' → T' produce ε, fin del nivel de mult/div", sym)
	case nt==NT_F && sym=="(": return "Lookahead '(' → F es subexpresión entre paréntesis"
	default: return fmt.Sprintf("Lookahead '%s' → F es terminal, se consume directamente", sym)
	}
}

type TraceStep struct {
	Produccion, Descripcion, Tipo, Pila, Entrada string
}

type StkSym struct{ sym string; val float64 }

func runParser(expr string) (result float64, symbolic bool, steps []TraceStep, err error) {
	defer func() {
		if r := recover(); r != nil { err = fmt.Errorf("%v", r) }
	}()

	lexer := NewLexer(expr)
	cur := lexer.NextToken()

	// pila sintáctica
	synStk := []string{"$", NT_E}
	// pila semántica de valores
	valStk := []float64{}
	opStk  := []string{}

	pilaStr := func() string { return strings.Join(synStk, " ") }

	applyOp := func() {
		if len(valStk) < 2 || len(opStk) == 0 { return }
		b, a := valStk[len(valStk)-1], valStk[len(valStk)-2]
		op := opStk[len(opStk)-1]
		valStk = valStk[:len(valStk)-2]
		opStk  = opStk[:len(opStk)-1]
		switch op {
		case "+": valStk = append(valStk, a+b)
		case "-": valStk = append(valStk, a-b)
		case "*": valStk = append(valStk, a*b)
		case "/": valStk = append(valStk, a/b)
		}
	}

	for len(synStk) > 0 {
		top := synStk[len(synStk)-1]
		sym := string(cur.Type)
		pila := pilaStr()

		if top=="$" && sym=="$" {
			steps = append(steps, TraceStep{"Fin de entrada '$'","Pila y entrada vacías → expresión VÁLIDA","accept",pila,cur.Value})
			break
		}

		if !isNT(top) {
			match := top==sym || (top=="number" && cur.Type==NUMBER) || (top=="id" && cur.Type==ID)
			if !match { panic(fmt.Sprintf("se esperaba '%s' pero se encontró '%s'", top, cur.Value)) }

			steps = append(steps, TraceStep{
				fmt.Sprintf("coincidir '%s'", cur.Value),
				fmt.Sprintf("Token '%s' coincide con el tope '%s' → se desapila y avanza la entrada", cur.Value, top),
				"match", pila, cur.Value,
			})

			// semántica
			if cur.Type == NUMBER {
				v, _ := strconv.ParseFloat(cur.Value, 64)
				valStk = append(valStk, v)
				if len(opStk) > 0 && (opStk[len(opStk)-1]=="*" || opStk[len(opStk)-1]=="/") {
					if len(valStk) >= 2 { applyOp() }
				}
			} else if cur.Type == ID {
				symbolic = true
				valStk = append(valStk, 0)
			} else if cur.Type == PLUS || cur.Type == MINUS {
				if len(valStk) >= 2 && len(opStk) > 0 { applyOp() }
				opStk = append(opStk, string(cur.Type))
			} else if cur.Type == TIMES || cur.Type == DIV {
				opStk = append(opStk, string(cur.Type))
			} else if cur.Type == RPAREN {
				for len(opStk) > 0 && len(valStk) >= 2 { applyOp() }
			}

			synStk = synStk[:len(synStk)-1]
			cur = lexer.NextToken()
		} else {
			row := table[top]
			prod, ok := row[sym]
			if !ok { panic(fmt.Sprintf("error sintáctico: no hay producción para [%s, %s]", top, sym)) }

			prodStr := top + " → "
			if len(prod)==0 { prodStr += "ε" } else { prodStr += strings.Join(prod, " ") }
			tipo := "expand"
			if len(prod)==0 { tipo = "epsilon" }

			steps = append(steps, TraceStep{prodStr, prodDesc(top, sym, prod), tipo, pila, cur.Value})
			synStk = synStk[:len(synStk)-1]
			for i := len(prod)-1; i >= 0; i-- { synStk = append(synStk, prod[i]) }
		}
	}

	for len(opStk) > 0 && len(valStk) >= 2 { applyOp() }
	if len(valStk) > 0 { result = valStk[0] }
	return
}

// =====================================================
// HTML
// =====================================================

const htmlPage = `<!DOCTYPE html>
<html lang="es">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Analizador Sintáctico — No Recursivo</title>
<style>
  @import url('https://fonts.googleapis.com/css2?family=JetBrains+Mono:wght@400;600;700&family=Inter:wght@400;500;600;700&display=swap');
  :root{
    --bg:#0d0f1a;--surface:#131626;--surf2:#1a1e35;--border:#252a45;
    --accent:#34d399;--accent2:#6ee7b7;--blue:#67e8f9;--yellow:#fbbf24;
    --green:#4ade80;--text:#c8d0e8;--muted:#5a6080;
    --mono:'JetBrains Mono','Courier New',monospace;--sans:'Inter',Arial,sans-serif;
  }
  *{box-sizing:border-box;margin:0;padding:0;}
  body{background:var(--bg);color:var(--text);font-family:var(--sans);min-height:100vh;}

  .topbar{background:var(--surface);border-bottom:1px solid var(--border);padding:14px 32px;display:flex;align-items:center;gap:10px;}
  .dot{width:12px;height:12px;border-radius:50%;}.dr{background:#ff5f57;}.dy{background:#febc2e;}.dg{background:#28c840;}
  .topbar-title{font-family:var(--mono);font-size:0.88em;color:var(--muted);margin-left:14px;}

  .page{max-width:820px;margin:0 auto;padding:40px 24px 60px;}
  h1{font-size:1.55em;font-weight:700;color:#e8ecff;margin-bottom:6px;}
  .subtitle{font-family:var(--mono);font-size:0.82em;color:var(--muted);margin-bottom:28px;}

  .badge{display:inline-flex;align-items:center;gap:6px;padding:4px 14px;
    background:rgba(52,211,153,0.1);border:1px solid rgba(52,211,153,0.3);
    border-radius:20px;font-family:var(--mono);font-size:0.75em;color:var(--accent2);margin-bottom:20px;}
  .badge::before{content:'';width:7px;height:7px;border-radius:50%;background:var(--accent);}

  .card{background:var(--surface);border:1px solid var(--border);border-radius:14px;padding:28px;margin-bottom:20px;}
  .input-label{font-size:0.82em;font-weight:600;color:var(--muted);text-transform:uppercase;letter-spacing:1px;margin-bottom:10px;}
  .input-row{display:flex;gap:10px;}
  input[type=text]{flex:1;padding:13px 18px;background:var(--surf2);border:1px solid var(--border);border-radius:9px;
    color:#e8ecff;font-family:var(--mono);font-size:1.05em;outline:none;transition:border-color 0.2s,box-shadow 0.2s;}
  input[type=text]:focus{border-color:var(--accent);box-shadow:0 0 0 3px rgba(52,211,153,0.15);}
  input[type=text]::placeholder{color:var(--muted);}
  .btn{padding:13px 26px;background:var(--accent);border:none;border-radius:9px;color:#0d1a12;
    font-weight:700;font-size:0.97em;cursor:pointer;white-space:nowrap;transition:background 0.2s,transform 0.1s;}
  .btn:hover{background:var(--accent2);}.btn:active{transform:scale(0.97);}
  .examples{display:flex;flex-wrap:wrap;gap:8px;margin-top:14px;}
  .ex{padding:5px 14px;background:var(--surf2);border:1px solid var(--border);border-radius:20px;
    font-family:var(--mono);font-size:0.82em;color:var(--accent2);cursor:pointer;transition:all 0.15s;}
  .ex:hover{border-color:var(--accent);background:rgba(52,211,153,0.08);}

  .result-card{background:var(--surface);border:1px solid var(--border);border-radius:14px;
    padding:24px 28px;margin-bottom:20px;display:flex;align-items:center;gap:24px;}
  .result-label{font-size:0.78em;font-weight:600;color:var(--muted);text-transform:uppercase;letter-spacing:1px;margin-bottom:6px;}
  .result-expr{font-family:var(--mono);font-size:1em;color:var(--text);}
  .result-divider{width:1px;height:56px;background:var(--border);}
  .result-value{font-family:var(--mono);font-size:2.6em;font-weight:700;color:var(--accent2);line-height:1;}
  .result-eq{font-family:var(--mono);font-size:1.4em;color:var(--muted);margin-right:8px;}
  .result-right{display:flex;flex-direction:column;align-items:flex-start;}
  .result-valid{display:inline-flex;align-items:center;gap:6px;margin-top:6px;
    padding:3px 10px;background:rgba(74,222,128,0.1);border:1px solid rgba(74,222,128,0.25);
    border-radius:12px;font-size:0.75em;color:var(--green);}
  .status-err{padding:12px 18px;background:rgba(255,80,80,0.07);border:1px solid rgba(255,80,80,0.25);
    border-radius:9px;color:#ff7070;font-size:0.9em;font-weight:600;margin-bottom:16px;}

  .trace-header{font-family:var(--mono);font-size:0.72em;color:var(--muted);
    text-transform:uppercase;letter-spacing:1.5px;margin-bottom:14px;
    padding-bottom:10px;border-bottom:1px solid var(--border);}
  .trace{display:flex;flex-direction:column;gap:4px;max-height:440px;overflow-y:auto;padding-right:6px;}
  .trace::-webkit-scrollbar{width:4px;}
  .trace::-webkit-scrollbar-thumb{background:var(--border);border-radius:4px;}

  .step{display:flex;align-items:flex-start;gap:12px;padding:10px 14px;border-radius:8px;border-left:3px solid transparent;}
  .step:hover{background:rgba(255,255,255,0.03);}
  .step.expand{border-color:var(--accent);}.step.match{border-color:var(--blue);}
  .step.epsilon{border-color:var(--yellow);}.step.accept{border-color:var(--green);background:rgba(74,222,128,0.04);}
  .step-n{font-family:var(--mono);font-size:0.7em;color:var(--muted);min-width:26px;padding-top:2px;}
  .step-arrow{font-family:var(--mono);font-size:0.9em;padding-top:1px;min-width:14px;}
  .step.expand .step-arrow{color:var(--accent);}.step.match .step-arrow{color:var(--blue);}
  .step.epsilon .step-arrow{color:var(--yellow);}.step.accept .step-arrow{color:var(--green);}
  .step-body{flex:1;}
  .step-rule{font-family:var(--mono);font-size:0.92em;font-weight:600;margin-bottom:3px;}
  .step.expand .step-rule{color:var(--accent2);}.step.match .step-rule{color:var(--blue);}
  .step.epsilon .step-rule{color:var(--yellow);}.step.accept .step-rule{color:var(--green);}
  .step-desc{font-size:0.8em;color:var(--muted);line-height:1.45;}
  .step-meta{font-family:var(--mono);font-size:0.72em;color:#3a4060;margin-top:3px;}
</style>
</head>
<body>
<div class="topbar">
  <div class="dot dr"></div><div class="dot dy"></div><div class="dot dg"></div>
  <span class="topbar-title">analizador-sintactico · parser_no_recursivo.go · :8082</span>
</div>
<div class="page">
  <h1>Analizador Sintáctico Predictivo</h1>
  <p class="subtitle">Método sintáctico descendente — tabla LL(1) + pila explícita</p>
  <div class="badge">LL(1) · No Recursivo · Tabla de Análisis</div>

  <div class="card">
    <div class="input-label">Expresión Matemática a Evaluar</div>
    <div class="input-row">
      <input type="text" id="expr" placeholder="ej: 3 + 5 * (2 - 1)"
        onkeydown="if(event.key==='Enter') analizar()">
      <button class="btn" onclick="analizar()">Analizar</button>
    </div>
    <div class="examples">
      <span class="ex" onclick="set('3+5')">3+5</span>
      <span class="ex" onclick="set('10-2*3')">10-2*3</span>
      <span class="ex" onclick="set('(4+6)/2')">(4+6)/2</span>
      <span class="ex" onclick="set('3+5*(2-1)')">3+5*(2-1)</span>
      <span class="ex" onclick="set('100/4/5')">100/4/5</span>
      <span class="ex" onclick="set('a+a*(a+a)')">a+a*(a+a)</span>
    </div>
  </div>

  <div id="output"></div>
</div>
<script>
function set(v){document.getElementById('expr').value=v;analizar();}
const arrows={expand:'→',match:'✓',epsilon:'ε',accept:'✓'};
function fmtNum(n){const f=parseFloat(n);if(isNaN(f))return null;return Number.isInteger(f)?f.toString():parseFloat(f.toFixed(6)).toString();}

async function analizar(){
  const expr=document.getElementById('expr').value.trim();
  if(!expr)return;
  const res=await fetch('/parse?expr='+encodeURIComponent(expr));
  const data=await res.json();
  const out=document.getElementById('output');
  if(data.error){out.innerHTML='<div class="card"><div class="status-err">✗ Error sintáctico: '+data.error+'</div></div>';return;}

  const numStr=data.symbolic?null:fmtNum(data.result);
  const resultCard='<div class="result-card">'
    +'<div><div class="result-label">Expresión</div><div class="result-expr">'+expr+'</div></div>'
    +'<div class="result-divider"></div>'
    +'<div class="result-right">'
      +(numStr!==null
        ?'<div class="result-label">Resultado</div>'
          +'<div style="display:flex;align-items:baseline;gap:6px">'
            +'<span class="result-eq">=</span>'
            +'<span class="result-value">'+numStr+'</span>'
          +'</div>'
        :'<div class="result-label">Resultado</div>'
          +'<div style="font-family:var(--mono);color:var(--accent2);font-size:1.2em">Expresión simbólica</div>')
      +'<span class="result-valid">✓ Expresión VÁLIDA</span>'
    +'</div>'
  +'</div>';

  const steps=data.steps.map((s,i)=>
    '<div class="step '+s.tipo+'">'
      +'<span class="step-n">'+(i+1)+'</span>'
      +'<span class="step-arrow">'+(arrows[s.tipo]||'→')+'</span>'
      +'<div class="step-body">'
        +'<div class="step-rule">'+s.produccion+'</div>'
        +'<div class="step-desc">'+s.descripcion+'</div>'
        +'<div class="step-meta">pila: [ '+s.pila+' ] &nbsp;·&nbsp; entrada: '+s.entrada+'</div>'
      +'</div>'
    +'</div>'
  ).join('');

  out.innerHTML=resultCard+'<div class="card"><div class="trace-header">Traza Gramatical (Derivación)</div><div class="trace">'+steps+'</div></div>';
}
</script>
</body>
</html>`

func parseHandler(w http.ResponseWriter, r *http.Request) {
	expr := r.URL.Query().Get("expr")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	result, symbolic, steps, err := runParser(expr)
	if err != nil { fmt.Fprintf(w, `{"error":%q}`, err.Error()); return }
	var sb strings.Builder
	sym := "false"
	if symbolic { sym = "true" }
	sb.WriteString(fmt.Sprintf(`{"result":%s,"symbolic":%s,"steps":[`, formatFloat(result), sym))
	for i, s := range steps {
		if i > 0 { sb.WriteString(",") }
		sb.WriteString(fmt.Sprintf(`{"produccion":%q,"descripcion":%q,"tipo":%q,"pila":%q,"entrada":%q}`,
			s.Produccion, s.Descripcion, s.Tipo, s.Pila, s.Entrada))
	}
	sb.WriteString(`]}`)
	fmt.Fprint(w, sb.String())
}

func formatFloat(f float64) string {
	if f == float64(int64(f)) { return fmt.Sprintf("%d", int64(f)) }
	return strconv.FormatFloat(f, 'f', 6, 64)
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, htmlPage)
}

func main() {
	port := "8082"
	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/parse", parseHandler)
	fmt.Printf("\n✓  Parser No Recursivo  →  http://localhost:%s\n\n", port)
	http.ListenAndServe(":"+port, nil)
}
