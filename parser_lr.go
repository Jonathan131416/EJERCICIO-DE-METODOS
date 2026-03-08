package main

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"unicode"
)

// =====================================================
// PARSER LR(0) - Método Sintáctico Ascendente
//   1: expr → expr + term    5: term → term / factor
//   2: expr → expr - term    6: term → factor
//   3: expr → term           7: factor → ( expr )
//   4: term → term * factor  8: factor → number | id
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

type ActionType int
const (SHIFT ActionType = iota; REDUCE; ACCEPT; ERROR)
type Action struct{ T ActionType; V int }

type Prod struct{ Left string; Len, Num int; Name, Desc string }

var prods = []Prod{
	{"expr",3,1,"expr → expr + term","Reducción de suma: (expr + term) → expr"},
	{"expr",3,2,"expr → expr - term","Reducción de resta: (expr - term) → expr"},
	{"expr",1,3,"expr → term","Un término completo forma una expresión"},
	{"term",3,4,"term → term * factor","Reducción de multiplicación: (term * factor) → term"},
	{"term",3,5,"term → term / factor","Reducción de división: (term / factor) → term"},
	{"term",1,6,"term → factor","Un factor completo forma un término"},
	{"factor",3,7,"factor → ( expr )","Subexpresión entre paréntesis → factor"},
	{"factor",1,8,"factor → id/number","Identificador o número → factor (unidad mínima)"},
}

func sh(n int) Action { return Action{SHIFT, n} }
func rd(n int) Action { return Action{REDUCE, n} }
var acc = Action{ACCEPT,0}
var er  = Action{ERROR,0}

// Terminales: +  -  *  /  (  )  num/id  $
//              0  1  2  3  4  5    6    7
var actionTable = [][]Action{
	/*0*/ {er,er,er,er,sh(4),er,sh(14),er},
	/*1*/ {sh(5),sh(6),er,er,er,er,er,acc},
	/*2*/ {rd(3),rd(3),sh(7),sh(8),er,rd(3),er,rd(3)},
	/*3*/ {rd(6),rd(6),rd(6),rd(6),er,rd(6),er,rd(6)},
	/*4*/ {er,er,er,er,sh(4),er,sh(14),er},
	/*5*/ {er,er,er,er,sh(4),er,sh(14),er},
	/*6*/ {er,er,er,er,sh(4),er,sh(14),er},
	/*7*/ {er,er,er,er,sh(4),er,sh(14),er},
	/*8*/ {er,er,er,er,sh(4),er,sh(14),er},
	/*9*/ {sh(5),sh(6),er,er,er,sh(15),er,er},
	/*10*/{rd(1),rd(1),sh(7),sh(8),er,rd(1),er,rd(1)},
	/*11*/{rd(2),rd(2),sh(7),sh(8),er,rd(2),er,rd(2)},
	/*12*/{rd(4),rd(4),rd(4),rd(4),er,rd(4),er,rd(4)},
	/*13*/{rd(5),rd(5),rd(5),rd(5),er,rd(5),er,rd(5)},
	/*14*/{rd(8),rd(8),rd(8),rd(8),er,rd(8),er,rd(8)},
	/*15*/{rd(7),rd(7),rd(7),rd(7),er,rd(7),er,rd(7)},
}

var gotoTable = [][]int{
	/*0*/{1,2,3},/*1*/{-1,-1,-1},/*2*/{-1,-1,-1},/*3*/{-1,-1,-1},
	/*4*/{9,2,3},/*5*/{-1,10,3},/*6*/{-1,11,3},/*7*/{-1,-1,12},
	/*8*/{-1,-1,13},/*9*/{-1,-1,-1},/*10*/{-1,-1,-1},/*11*/{-1,-1,-1},
	/*12*/{-1,-1,-1},/*13*/{-1,-1,-1},/*14*/{-1,-1,-1},/*15*/{-1,-1,-1},
}

func ntIdx(nt string) int {
	switch nt { case "expr":return 0; case "term":return 1; case "factor":return 2 }
	return -1
}
func tiIdx(t TokenType) int {
	switch t {
	case PLUS:return 0; case MINUS:return 1; case TIMES:return 2; case DIV:return 3
	case LPAREN:return 4; case RPAREN:return 5; case NUMBER,ID:return 6; case EOF:return 7
	}
	return -1
}

type StackItem struct{ State int; Label string; Val float64 }
type TraceStep struct{ Produccion, Descripcion, Tipo, Pila, Entrada string }

func runParser(expr string) (result float64, symbolic bool, steps []TraceStep, err error) {
	defer func() {
		if r := recover(); r != nil { err = fmt.Errorf("%v", r) }
	}()

	lexer := NewLexer(expr)
	cur := lexer.NextToken()
	stk := []StackItem{{0,"inicio",0}}

	pilaStr := func() string {
		ss := []string{}
		for _, it := range stk { ss = append(ss, fmt.Sprintf("%d", it.State)) }
		return strings.Join(ss, "→")
	}
	topState := func() int { return stk[len(stk)-1].State }

	evalProd := func(p Prod, items []StackItem) float64 {
		switch p.Num {
		case 1: return items[0].Val + items[2].Val
		case 2: return items[0].Val - items[2].Val
		case 3: return items[0].Val
		case 4: return items[0].Val * items[2].Val
		case 5: return items[0].Val / items[2].Val
		case 6: return items[0].Val
		case 7: return items[1].Val
		case 8: return items[0].Val
		}
		return 0
	}

	for {
		state := topState()
		ti := tiIdx(cur.Type)
		if ti < 0 { panic(fmt.Sprintf("token no reconocido: '%s'", cur.Value)) }
		act := actionTable[state][ti]
		pila := pilaStr()

		switch act.T {
		case SHIFT:
			val := 0.0
			if cur.Type == NUMBER {
				val, _ = strconv.ParseFloat(cur.Value, 64)
			} else if cur.Type == ID {
				symbolic = true
			}
			steps = append(steps, TraceStep{
				fmt.Sprintf("DESPLAZAR '%s' → estado %d", cur.Value, act.V),
				fmt.Sprintf("El token '%s' se desplaza a la pila. El autómata pasa al estado %d.", cur.Value, act.V),
				"shift", pila, cur.Value,
			})
			stk = append(stk, StackItem{act.V, cur.Value, val})
			cur = lexer.NextToken()

		case REDUCE:
			p := prods[act.V-1]
			syms := []string{}
			for i := len(stk)-p.Len; i < len(stk); i++ { syms = append(syms, stk[i].Label) }
			rhs := stk[len(stk)-p.Len:]
			resVal := evalProd(p, rhs)
			steps = append(steps, TraceStep{
				p.Name,
				fmt.Sprintf("%s. Símbolos: [ %s ]", p.Desc, strings.Join(syms, " ")),
				"reduce", pila, cur.Value,
			})
			stk = stk[:len(stk)-p.Len]
			ns := gotoTable[topState()][ntIdx(p.Left)]
			stk = append(stk, StackItem{ns, p.Left, resVal})

		case ACCEPT:
			result = stk[len(stk)-1].Val
			steps = append(steps, TraceStep{
				"Aceptar '$'",
				"Pila con símbolo inicial y entrada '$' → la expresión es sintácticamente VÁLIDA",
				"accept", pila, cur.Value,
			})
			return

		case ERROR:
			panic(fmt.Sprintf("error sintáctico en estado %d con token '%s'", state, cur.Value))
		}
	}
}

// =====================================================
// HTML
// =====================================================

const htmlPage = `<!DOCTYPE html>
<html lang="es">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Analizador Sintáctico — LR Ascendente</title>
<style>
  @import url('https://fonts.googleapis.com/css2?family=JetBrains+Mono:wght@400;600;700&family=Inter:wght@400;500;600;700&display=swap');
  :root{
    --bg:#0d0f1a;--surface:#131626;--surf2:#1a1e35;--border:#252a45;
    --orange:#fb923c;--orange2:#fdba74;--red:#f87171;--green:#4ade80;
    --yellow:#fbbf24;--text:#c8d0e8;--muted:#5a6080;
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
    background:rgba(251,146,60,0.1);border:1px solid rgba(251,146,60,0.3);
    border-radius:20px;font-family:var(--mono);font-size:0.75em;color:var(--orange2);margin-bottom:20px;}
  .badge::before{content:'';width:7px;height:7px;border-radius:50%;background:var(--orange);}

  .card{background:var(--surface);border:1px solid var(--border);border-radius:14px;padding:28px;margin-bottom:20px;}
  .input-label{font-size:0.82em;font-weight:600;color:var(--muted);text-transform:uppercase;letter-spacing:1px;margin-bottom:10px;}
  .input-row{display:flex;gap:10px;}
  input[type=text]{flex:1;padding:13px 18px;background:var(--surf2);border:1px solid var(--border);border-radius:9px;
    color:#e8ecff;font-family:var(--mono);font-size:1.05em;outline:none;transition:border-color 0.2s,box-shadow 0.2s;}
  input[type=text]:focus{border-color:var(--orange);box-shadow:0 0 0 3px rgba(251,146,60,0.15);}
  input[type=text]::placeholder{color:var(--muted);}
  .btn{padding:13px 26px;background:var(--orange);border:none;border-radius:9px;color:#1a0800;
    font-weight:700;font-size:0.97em;cursor:pointer;white-space:nowrap;transition:background 0.2s,transform 0.1s;}
  .btn:hover{background:var(--orange2);}.btn:active{transform:scale(0.97);}
  .examples{display:flex;flex-wrap:wrap;gap:8px;margin-top:14px;}
  .ex{padding:5px 14px;background:var(--surf2);border:1px solid var(--border);border-radius:20px;
    font-family:var(--mono);font-size:0.82em;color:var(--orange2);cursor:pointer;transition:all 0.15s;}
  .ex:hover{border-color:var(--orange);background:rgba(251,146,60,0.08);}

  .result-card{background:var(--surface);border:1px solid var(--border);border-radius:14px;
    padding:24px 28px;margin-bottom:20px;display:flex;align-items:center;gap:24px;}
  .result-label{font-size:0.78em;font-weight:600;color:var(--muted);text-transform:uppercase;letter-spacing:1px;margin-bottom:6px;}
  .result-expr{font-family:var(--mono);font-size:1em;color:var(--text);}
  .result-divider{width:1px;height:56px;background:var(--border);}
  .result-value{font-family:var(--mono);font-size:2.6em;font-weight:700;color:var(--orange2);line-height:1;}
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
  .step.shift{border-color:var(--orange);}.step.reduce{border-color:var(--red);}
  .step.accept{border-color:var(--green);background:rgba(74,222,128,0.04);}
  .step-n{font-family:var(--mono);font-size:0.7em;color:var(--muted);min-width:26px;padding-top:2px;}
  .step-arrow{font-family:var(--mono);font-size:0.9em;padding-top:1px;min-width:18px;}
  .step.shift .step-arrow{color:var(--orange);}.step.reduce .step-arrow{color:var(--red);}
  .step.accept .step-arrow{color:var(--green);}
  .step-body{flex:1;}
  .step-rule{font-family:var(--mono);font-size:0.92em;font-weight:600;margin-bottom:3px;}
  .step.shift .step-rule{color:var(--orange2);}.step.reduce .step-rule{color:#fca5a5;}
  .step.accept .step-rule{color:var(--green);}
  .step-desc{font-size:0.8em;color:var(--muted);line-height:1.45;}
  .step-meta{font-family:var(--mono);font-size:0.72em;color:#3a4060;margin-top:3px;}
</style>
</head>
<body>
<div class="topbar">
  <div class="dot dr"></div><div class="dot dy"></div><div class="dot dg"></div>
  <span class="topbar-title">analizador-sintactico · parser_lr.go · :8083</span>
</div>
<div class="page">
  <h1>Analizador Sintáctico Ascendente</h1>
  <p class="subtitle">Método sintáctico ascendente — tabla ACTION / GOTO</p>
  <div class="badge">LR(0) · Ascendente · SHIFT-REDUCE</div>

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
const arrows={shift:'⇒',reduce:'↩',accept:'✓'};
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
          +'<div style="font-family:var(--mono);color:var(--orange2);font-size:1.2em">Expresión simbólica</div>')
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

  out.innerHTML=resultCard+'<div class="card"><div class="trace-header">Traza Gramatical — Tabla ACTION / GOTO</div><div class="trace">'+steps+'</div></div>';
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
	sym := "false"; if symbolic { sym = "true" }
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
	port := "8083"
	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/parse", parseHandler)
	fmt.Printf("\n✓  Parser LR Ascendente  →  http://localhost:%s\n\n", port)
	http.ListenAndServe(":"+port, nil)
}
