package main

const paginaHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1732 — Handball Playbook</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 500px at 85% -10%,#fbbf2433,transparent),#171106;color:#f4f7f5;min-height:100vh}
.wrap{max-width:1120px;margin:0 auto;padding:28px 18px 48px}
header{display:flex;flex-wrap:wrap;gap:16px;align-items:flex-start;justify-content:space-between}
h1{font-size:clamp(27px,5vw,45px);margin:4px 0;line-height:1.08}.sub{color:#dec79c;max-width:650px;line-height:1.5}
.badge{color:#fbbf24;font-weight:800;letter-spacing:.18em}
.langs{display:flex;gap:6px;background:rgba(255,255,255,.06);padding:5px;border-radius:999px;backdrop-filter:blur(10px);flex-wrap:wrap}
.langs button{border:0;background:transparent;color:#f4f7f5;padding:8px 16px;border-radius:999px;cursor:pointer;font-weight:700}
.langs button.on{background:#fbbf24;color:#101418}
.card{background:#2a1e08d9;border:1px solid #fbbf2455;border-radius:24px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.45);min-width:0}
.grid{display:grid;gap:18px;margin-top:20px;grid-template-columns:1fr 1.2fr}@media(max-width:840px){.grid{grid-template-columns:1fr}}
.metrics{display:grid;grid-template-columns:repeat(auto-fit,minmax(128px,1fr));gap:12px}
.metric{background:rgba(255,255,255,.05);border-radius:18px;padding:16px;min-width:0}
.metric b{font-size:clamp(23px,4vw,35px);display:block;color:#fbbf24;overflow-wrap:anywhere}
.metric span,.fld span{color:#dec79c;font-size:13px;line-height:1.35}
.fld{display:flex;flex-direction:column;gap:6px;flex:1 1 150px;min-width:0}
input{background:#171106;border:1px solid #fbbf2466;color:#f4f7f5;border-radius:12px;padding:12px;font-size:16px;width:100%}
form{display:flex;flex-wrap:wrap;gap:12px;align-items:end}
button.go{background:#fbbf24;color:#101418;border:0;border-radius:999px;padding:13px 26px;font-weight:800;cursor:pointer;flex:1 1 180px}
table{width:100%;border-collapse:collapse}td{padding:9px 6px;border-bottom:1px solid rgba(255,255,255,.08);overflow-wrap:anywhere}
td:last-child{text-align:right;font-weight:700}
.chips{display:flex;flex-wrap:wrap;gap:10px}
.chip{background:#fbbf241f;border:1px solid #fbbf2466;border-radius:999px;padding:9px 15px;font-weight:600}
footer{color:#dec79c;margin-top:22px;font-size:13px;line-height:1.5}
svg{width:100%;height:auto;display:block}
</style></head><body><div class="wrap">
<header><div><div class="badge">ARA 1732</div><h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p></div>
<nav class="langs" aria-label="Language">
<button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<div class="grid">
<section class="card"><h2 data-i18n="hero"></h2><div id="hero"></div>
<div class="metrics" id="metrics" style="margin-top:16px"></div></section>
<section class="card"><h2 data-i18n="calculate"></h2>
<form id="form"><label class="fld"><span data-i18n="in_defense"></span><input id="f_defense" type="number" step="any" min="1" max="3" value="2"></label><label class="fld"><span data-i18n="in_pace"></span><input id="f_pace" type="number" step="any" min="0" max="10" value="6"></label><label class="fld"><span data-i18n="in_shots"></span><input id="f_shots" type="number" step="any" min="10" max="60" value="42"></label><label class="fld"><span data-i18n="in_goals"></span><input id="f_goals" type="number" step="any" min="0" max="40" value="26"></label><label class="fld"><span data-i18n="in_turnovers"></span><input id="f_turnovers" type="number" step="any" min="0" max="25" value="9"></label><label class="fld"><span data-i18n="in_fast_breaks"></span><input id="f_fast_breaks" type="number" step="any" min="0" max="20" value="7"></label><button class="go" type="submit" data-i18n="calculate"></button></form>
<h3 data-i18n="result"></h3><div id="rows"></div>
<p class="sub" data-i18n="note"></p></section>
</div>
<section class="card" style="margin-top:18px"><h2 data-i18n="plan"></h2><div class="chips" id="chips"></div></section>
<footer data-i18n="footer"></footer></div>
<script>
const I18N = {"en": {"title": "Handball Playbook", "subtitle": "Formations, fast breaks and defence — a local playbook for the 40×20 court.", "hero": "The arc and the pivot", "calculate": "Call the play", "result": "Playbook reading", "plan": "Play menu", "note": "Defence: 1 = 6-0 wall, 2 = 5-1, 3 = 3-2-1 aggressive. Heuristics for training talk, not official statistics.", "rec_high": "Push the fast break — efficiency and transition agree", "rec_mid": "Solid base — feed the pivot to bend the wall", "rec_low": "Slow it down, protect the ball, rebuild the attack", "rec_warn": "Turnovers are feeding their break — value every pass", "score_label": "Board score /100", "recommendation": "Recommendation", "footer": "ARA 1732 · runs only on 127.0.0.1:17320 · no data leaves this machine", "in_defense": "Defence (1=6-0, 2=5-1, 3=3-2-1)", "in_pace": "Pace (0–10)", "in_shots": "Shots taken", "in_goals": "Goals scored", "in_turnovers": "Turnovers", "in_fast_breaks": "Fast breaks", "m_efficiency": "Shooting efficiency", "m_defence_score": "Defensive solidity", "m_transition": "Transition threat", "m_security": "Ball security", "r_score": "Overall score /100", "r_recommendation": "Recommendation", "chip_cross": "Back-court cross", "chip_pivot_screen": "Pivot screen", "chip_wing": "Wing finish", "chip_second_wave": "Second-wave break", "chip_seven": "Seven-metre routine"}, "pt": {"title": "Playbook de Handebol", "subtitle": "Formações, contra-ataques e defesa — um playbook local para a quadra de 40×20.", "hero": "O arco e o pivô", "calculate": "Chamar a jogada", "result": "Leitura do playbook", "plan": "Cardápio de jogadas", "note": "Defesa: 1 = 6-0 muralha, 2 = 5-1, 3 = 3-2-1 agressiva. Heurísticas para conversa de treino, não estatísticas oficiais.", "rec_high": "Acelere o contra-ataque — eficiência e transição concordam", "rec_mid": "Base sólida — alimente o pivô para entortar a muralha", "rec_low": "Desacelere, proteja a bola e reconstrua o ataque", "rec_warn": "Os erros estão alimentando o contra-ataque deles — valorize cada passe", "score_label": "Índice do quadro /100", "recommendation": "Recomendação", "footer": "ARA 1732 · roda só em 127.0.0.1:17320 · nenhum dado sai desta máquina", "in_defense": "Defesa (1=6-0, 2=5-1, 3=3-2-1)", "in_pace": "Ritmo (0–10)", "in_shots": "Arremessos tentados", "in_goals": "Gols marcados", "in_turnovers": "Erros de posse", "in_fast_breaks": "Contra-ataques", "m_efficiency": "Eficiência de arremesso", "m_defence_score": "Solidez defensiva", "m_transition": "Ameaça de transição", "m_security": "Segurança da bola", "r_score": "Índice geral /100", "r_recommendation": "Recomendação", "chip_cross": "Cruzamento dos armadores", "chip_pivot_screen": "Bloqueio do pivô", "chip_wing": "Finalização da ponta", "chip_second_wave": "Contra-ataque de segunda onda", "chip_seven": "Rotina dos sete metros"}, "es": {"title": "Playbook de Balonmano", "subtitle": "Formaciones, contraataques y defensa — un playbook local para la cancha de 40×20.", "hero": "El arco y el pívot", "calculate": "Llamar la jugada", "result": "Lectura del playbook", "plan": "Menú de jugadas", "note": "Defensa: 1 = 6-0 muro, 2 = 5-1, 3 = 3-2-1 agresiva. Heurísticas para charla de entrenamiento, no estadísticas oficiales.", "rec_high": "Empuja el contraataque — eficiencia y transición coinciden", "rec_mid": "Base sólida — alimenta al pívot para doblar el muro", "rec_low": "Frena, protege el balón y reconstruye el ataque", "rec_warn": "Las pérdidas alimentan su contraataque — valora cada pase", "score_label": "Índice del tablero /100", "recommendation": "Recomendación", "footer": "ARA 1732 · corre solo en 127.0.0.1:17320 · ningún dato sale de esta máquina", "in_defense": "Defensa (1=6-0, 2=5-1, 3=3-2-1)", "in_pace": "Ritmo (0–10)", "in_shots": "Lanzamientos intentados", "in_goals": "Goles marcados", "in_turnovers": "Pérdidas de balón", "in_fast_breaks": "Contraataques", "m_efficiency": "Eficiencia de lanzamiento", "m_defence_score": "Solidez defensiva", "m_transition": "Amenaza de transición", "m_security": "Seguridad del balón", "r_score": "Índice general /100", "r_recommendation": "Recomendación", "chip_cross": "Cruce de laterales", "chip_pivot_screen": "Bloqueo del pívot", "chip_wing": "Finalización del extremo", "chip_second_wave": "Contraataque de segunda oleada", "chip_seven": "Rutina de siete metros"}};
const FIELDS = ["defense", "pace", "shots", "goals", "turnovers", "fast_breaks"];
let lang = localStorage.getItem("ara1732-lang") || "en";
if (!I18N[lang]) lang = "en";
let last = null;
function t(k){ return (I18N[lang] && I18N[lang][k]) || I18N.en[k] || k; }
function applyLang(){
  document.documentElement.lang = lang === "pt" ? "pt-BR" : lang;
  document.querySelectorAll("[data-i18n]").forEach(el => el.textContent = t(el.dataset.i18n));
  document.querySelectorAll(".langs button").forEach(b => b.classList.toggle("on", b.dataset.lang === lang));
  if (last) render(last);
}
document.querySelectorAll(".langs button").forEach(b => b.onclick = () => {
  lang = b.dataset.lang; localStorage.setItem("ara1732-lang", lang); applyLang();
});
function heroSvg(d){ const A='#fbbf24';let s=<svg viewBox="0 0 700 400" role="img"><rect x="40" y="30" width="620" height="340" rx="16" fill="rgba(251,191,36,.06)" stroke="${A}" stroke-width="3"/><rect x="40" y="150" width="16" height="100" fill="${A}"/><path d="M56 80 A150 150 0 0 1 56 320" fill="none" stroke="${A}" stroke-width="3"/><path d="M56 40 A225 225 0 0 1 56 360" fill="none" stroke="${A}" stroke-dasharray="8 8" opacity=".65"/><text x="120" y="200" fill="${A}" font-size="15" font-weight="700">6 m</text><text x="205" y="200" fill="${A}" font-size="15" font-weight="700">9 m</text>;
const pts=[[300,80],[360,160],[300,320],[470,110],[470,290],[560,200],[180,200]];
pts.forEach((p,i)=>{s+=<circle cx="${p[0]}" cy="${p[1]}" r="23" fill="rgba(251,191,36,${.25+i*.09})" stroke="${A}" stroke-width="2"/><text x="${p[0]}" y="${p[1]+6}" fill="#fff8e6" font-size="15" font-weight="800" text-anchor="middle">${i+1}</text>;});
s+=<defs><marker id="ah" markerWidth="8" markerHeight="8" refX="6" refY="3" orient="auto"><path d="M0 0 L7 3 L0 6 Z" fill="${A}"/></marker></defs><path d="M470 110 Q380 60 320 85" fill="none" stroke="${A}" stroke-width="3" stroke-dasharray="7 6" marker-end="url(#ah)"/><path d="M560 200 Q420 200 215 200" fill="none" stroke="${A}" stroke-width="3" stroke-dasharray="7 6" marker-end="url(#ah)"/><text x="350" y="392" fill="${A}" font-size="20" font-weight="800" text-anchor="middle">${d.score.toFixed(0)} / 100</text></svg>;return s; }
function render(d){
  last = d;
  document.getElementById("metrics").innerHTML = d.metrics.map(m =>
    <div class="metric"><b>${m.v}</b><span>${t("m_"+m.k)}</span></div>).join("");
  document.getElementById("rows").innerHTML = "<table>" + d.rows.map(r =>
    <tr><td>${t("r_"+r.k)}</td><td>${String(r.v).startsWith("@")?t(String(r.v).slice(1)):r.v}</td></tr>).join("") + "</table>";
  document.getElementById("chips").innerHTML = d.chips.map(c =>
    <span class="chip">${t("chip_"+c)}</span>).join("");
  document.getElementById("hero").innerHTML = heroSvg(d);
}
async function load(){ const r = await fetch("/api/demo"); render(await r.json()); }
document.getElementById("form").onsubmit = async e => {
  e.preventDefault();
  const body = {}; FIELDS.forEach(f => body[f] = parseFloat(document.getElementById("f_"+f).value));
  const r = await fetch("/api/plan", {method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(body)});
  render(await r.json());
};
applyLang(); load();
</script></body></html>
`
