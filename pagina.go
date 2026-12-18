package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 2004 — Warehouse Robot Fleet Board</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,sans-serif;background:radial-gradient(900px 520px at 12% -10%,#818cf833,transparent),radial-gradient(820px 520px at 112% 112%,#38bdf82e,transparent),#070b14;color:#eef4ff}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#dbe7f5;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#818cf8,#38bdf8);color:#0a0f1c}
h1{font-size:clamp(28px,5vw,50px);margin:20px 0 4px;line-height:1.08}.sub{color:#a9bcd4;max-width:760px;line-height:1.55}
.grid{display:grid;gap:18px;margin-top:22px;.grid{grid-template-columns:1fr minmax(320px,460px)} .inputsCard{order:2}}
@media(max-width:860px){.grid{grid-template-columns:1fr}}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.35);min-width:0}
.heroCard svg{width:100%;height:auto;display:block}
.dash{animation:dashmove 1.6s linear infinite}@keyframes dashmove{to{stroke-dashoffset:-36}}
.fld{display:block;margin:14px 0}.fld>span:first-child{display:block;color:#c3d4e8;font-size:14px;margin-bottom:6px}
.row{display:flex;gap:10px;align-items:center}.row input[type=range]{flex:1;accent-color:#818cf8;min-width:0}
.row input[type=number]{width:92px;border-radius:12px;border:1px solid rgba(255,255,255,.22);background:rgba(0,0,0,.35);color:#fff;padding:9px}
.btn{border:0;border-radius:999px;padding:12px 22px;font-weight:800;background:linear-gradient(90deg,#818cf8,#38bdf8);color:#0a0f1c;cursor:pointer;margin:10px 8px 0 0}
.btn.ghost{background:rgba(255,255,255,.1);color:#eef4ff;border:1px solid rgba(255,255,255,.25)}
.verdict{font-size:clamp(26px,4vw,42px);font-weight:850;color:#818cf8;line-height:1.1}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:14px;margin-top:16px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12);border-radius:20px;padding:16px;min-width:0}
.kpi b{font-size:30px;display:block;overflow-wrap:anywhere}.kpi span{color:#a9bcd4;font-size:12px;text-transform:uppercase;letter-spacing:.07em}
.warn{padding:12px 16px;border-radius:16px;background:rgba(255,255,255,.06);margin-top:10px;border-left:6px solid #818cf8;line-height:1.5}
.note{color:#8fa6bf;font-size:14px;line-height:1.55;margin-top:18px}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 2004</strong><span style="padding:8px 6px;color:#a9bcd4" data-i18n="local"></span></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="grid">
<section class="card inputsCard"><h2 data-i18n="inputs"></h2>
<label class="fld"><span data-i18n="field_robots"></span><span class="row"><input type="range" id="r_robots" min="1" max="200" step="1" value="12"><input type="number" id="n_robots" min="1" max="200" step="1" value="12"></span></label>
<label class="fld"><span data-i18n="field_tasks_hour"></span><span class="row"><input type="range" id="r_tasks_hour" min="10" max="2000" step="5" value="68"><input type="number" id="n_tasks_hour" min="10" max="2000" step="5" value="68"></span></label>
<label class="fld"><span data-i18n="field_aisles"></span><span class="row"><input type="range" id="r_aisles" min="1" max="60" step="1" value="8"><input type="number" id="n_aisles" min="1" max="60" step="1" value="8"></span></label>
<label class="fld"><span data-i18n="field_avg_trip_min"></span><span class="row"><input type="range" id="r_avg_trip_min" min="1" max="60" step="0.5" value="6"><input type="number" id="n_avg_trip_min" min="1" max="60" step="0.5" value="6"></span></label>
<label class="fld"><span data-i18n="field_chargers"></span><span class="row"><input type="range" id="r_chargers" min="1" max="60" step="1" value="3"><input type="number" id="n_chargers" min="1" max="60" step="1" value="3"></span></label>
<label class="fld"><span data-i18n="field_battery_hours"></span><span class="row"><input type="range" id="r_battery_hours" min="1" max="16" step="0.5" value="5"><input type="number" id="n_battery_hours" min="1" max="16" step="0.5" value="5"></span></label>
<label class="fld"><span data-i18n="field_congestion_pct"></span><span class="row"><input type="range" id="r_congestion_pct" min="0" max="90" step="1" value="20"><input type="number" id="n_congestion_pct" min="0" max="90" step="1" value="20"></span></label>

<button class="btn" id="runBtn" data-i18n="run"></button><button class="btn ghost" id="demoBtn" data-i18n="demoBtn"></button>
<p class="note" data-i18n="note"></p></section>
<div>
<section class="card heroCard"><h2 data-i18n="heroTitle"></h2><svg viewBox="0 0 640 360" role="img" aria-label="aisle fleet grid"><g fill="rgba(255,255,255,.07)" stroke="rgba(255,255,255,.25)"><rect x="60" y="40" width="46" height="280" rx="8"/><rect x="170" y="40" width="46" height="280" rx="8"/><rect x="280" y="40" width="46" height="280" rx="8"/><rect x="390" y="40" width="46" height="280" rx="8"/><rect x="500" y="40" width="46" height="280" rx="8"/></g><path d="M138 320V70h64M248 320V120h64M358 320V70h64M468 320V160" fill="none" stroke="#818cf8" stroke-width="4" stroke-dasharray="10 8" class="dash"/><g fill="#38bdf8"><rect x="124" y="180" width="28" height="28" rx="7"/><rect x="234" y="90" width="28" height="28" rx="7"/><rect x="344" y="230" width="28" height="28" rx="7"/><rect x="454" y="140" width="28" height="28" rx="7"/></g><g id="heroMark"><circle cx="138" cy="320" r="14" fill="#818cf8"/><circle cx="138" cy="320" r="5" fill="#0b0d24"/></g><text x="52" y="352" fill="#c7d2fe" font-size="14">AISLES · CHARGE DOCK →</text></svg></section>
<section class="card" style="margin-top:18px"><h2 data-i18n="results"></h2>
<div class="verdict" id="verdict"></div><div class="kpis" id="kpis"></div>
<h3 data-i18n="warnings"></h3><div id="warns"></div></section>
</div></div></div>
<script>
const I18N = {"en": {"inputs": "Inputs", "run": "Run analysis", "demoBtn": "Load demo", "results": "Results", "verdict": "Verdict", "warnings": "Warnings & limits", "noWarnings": "No warnings for this scenario.", "note": "Local-first: this page talks only to 127.0.0.1 on your machine. No cloud, no telemetry.", "heroTitle": "Aisle fleet grid", "local": "LOCAL · 127.0.0.1", "title": "ARA 2004 — Warehouse Robot Fleet Board", "subtitle": "Fleet tasks, charging and aisle traffic on one board — see the bottleneck before it sees you.", "field_robots": "Robots", "field_tasks_hour": "Tasks per hour", "field_aisles": "Aisles", "field_avg_trip_min": "Average trip (min)", "field_chargers": "Chargers", "field_battery_hours": "Battery life (h)", "field_congestion_pct": "Aisle congestion (%)", "metric_capacity_hour": "Capacity / hour", "metric_utilization_pct": "Utilization", "metric_queue_min": "Queue wait", "metric_chargers_needed": "Chargers needed", "metric_throughput_day": "Throughput / day", "metric_idle_robots": "Idle robots", "warn_congestion": "Aisle congestion eats capacity: stagger routes or widen hot aisles.", "warn_chargers": "Too few chargers for the fleet rotation.", "warn_utilization": "Utilization above 85%: one failure cascades into queues.", "verdict_smooth": "Smooth flow", "verdict_busy": "Busy but coping", "verdict_bottleneck": "Bottleneck"}, "pt": {"inputs": "Entradas", "run": "Executar análise", "demoBtn": "Carregar demo", "results": "Resultados", "verdict": "Veredito", "warnings": "Avisos e limites", "noWarnings": "Sem avisos para este cenário.", "note": "Local primeiro: esta página fala só com 127.0.0.1 na sua máquina. Sem nuvem, sem telemetria.", "heroTitle": "Grade de corredores da frota", "local": "LOCAL · 127.0.0.1", "title": "ARA 2004 — Painel de Frota de Robôs de Armazém", "subtitle": "Tarefas da frota, recarga e tráfego de corredores num painel só — veja o gargalo antes que ele veja você.", "field_robots": "Robôs", "field_tasks_hour": "Tarefas por hora", "field_aisles": "Corredores", "field_avg_trip_min": "Viagem média (min)", "field_chargers": "Carregadores", "field_battery_hours": "Autonomia (h)", "field_congestion_pct": "Congestionamento (%)", "metric_capacity_hour": "Capacidade / hora", "metric_utilization_pct": "Utilização", "metric_queue_min": "Espera na fila", "metric_chargers_needed": "Carregadores necessários", "metric_throughput_day": "Vazão / dia", "metric_idle_robots": "Robôs ociosos", "warn_congestion": "Congestionamento come capacidade: escalone rotas ou alargue corredores quentes.", "warn_chargers": "Carregadores de menos para a rotação da frota.", "warn_utilization": "Utilização acima de 85%: uma falha cascateia em filas.", "verdict_smooth": "Fluxo suave", "verdict_busy": "Movimentado, mas aguentando", "verdict_bottleneck": "Gargalo"}, "es": {"inputs": "Entradas", "run": "Ejecutar análisis", "demoBtn": "Cargar demo", "results": "Resultados", "verdict": "Veredicto", "warnings": "Avisos y límites", "noWarnings": "Sin avisos para este escenario.", "note": "Local primero: esta página habla solo con 127.0.0.1 en tu máquina. Sin nube, sin telemetría.", "heroTitle": "Cuadrícula de pasillos de la flota", "local": "LOCAL · 127.0.0.1", "title": "ARA 2004 — Panel de Flota de Robots de Almacén", "subtitle": "Tareas de la flota, recarga y tráfico de pasillos en un solo panel: ve el cuello de botella antes de que te vea.", "field_robots": "Robots", "field_tasks_hour": "Tareas por hora", "field_aisles": "Pasillos", "field_avg_trip_min": "Viaje medio (min)", "field_chargers": "Cargadores", "field_battery_hours": "Autonomía (h)", "field_congestion_pct": "Congestión (%)", "metric_capacity_hour": "Capacidad / hora", "metric_utilization_pct": "Utilización", "metric_queue_min": "Espera en cola", "metric_chargers_needed": "Cargadores necesarios", "metric_throughput_day": "Rendimiento / día", "metric_idle_robots": "Robots ociosos", "warn_congestion": "La congestión consume capacidad: escalona rutas o ensancha pasillos calientes.", "warn_chargers": "Muy pocos cargadores para la rotación de la flota.", "warn_utilization": "Utilización sobre 85%: un fallo se propaga en colas.", "verdict_smooth": "Flujo suave", "verdict_busy": "Ocupado, pero aguantando", "verdict_bottleneck": "Cuello de botella"}};
const FIELDS = ["robots", "tasks_hour", "aisles", "avg_trip_min", "chargers", "battery_hours", "congestion_pct"];
const DEMO = {"robots": 12, "tasks_hour": 68, "aisles": 8, "avg_trip_min": 6, "chargers": 3, "battery_hours": 5, "congestion_pct": 20};
let lang = localStorage.getItem("ara2004-lang") || "en";
if (!I18N[lang]) lang = "en";
let last = null;
function t(k){ return I18N[lang][k] || k; }
function applyLang(){
  document.documentElement.lang = lang === "pt" ? "pt-BR" : lang;
  document.querySelectorAll("[data-i18n]").forEach(el => el.textContent = t(el.dataset.i18n));
  document.querySelectorAll("[data-lang]").forEach(b => b.classList.toggle("on", b.dataset.lang === lang));
  localStorage.setItem("ara2004-lang", lang);
  if (last) render(last);
}
function readInputs(){ const o = {}; FIELDS.forEach(k => o[k] = parseFloat(document.getElementById("n_"+k).value) || 0); return o; }
function render(r){
  last = r;
  document.getElementById("verdict").textContent = t("verdict_"+r.verdict);
  document.getElementById("kpis").innerHTML = r.metrics.map(m =>
    '<div class="kpi"><span>'+t("metric_"+m.key)+'</span><b>'+m.value.toFixed(2)+(m.unit?' <small>'+m.unit+'</small>':'')+'</b></div>').join("");
  document.getElementById("warns").innerHTML = r.warnings.length
    ? r.warnings.map(w => '<div class="warn">'+t("warn_"+w)+'</div>').join("")
    : '<div class="warn">'+t("noWarnings")+'</div>';
  const mark = document.getElementById("heroMark");
  if (mark && r.metrics.length){ const p = Math.max(0, Math.min(100, r.metrics[0].value)); mark.setAttribute("transform","translate("+(p-50)*1.6+",0)"); }
}
async function run(body){
  const res = await fetch(body ? "/api/board" : "/api/demo", body ? {method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(body)} : {});
  render(await res.json());
}
FIELDS.forEach(k => {
  const r = document.getElementById("r_"+k), num = document.getElementById("n_"+k);
  r.addEventListener("input", () => num.value = r.value);
  num.addEventListener("input", () => r.value = num.value);
});
document.querySelectorAll("[data-lang]").forEach(b => b.addEventListener("click", () => { lang = b.dataset.lang; applyLang(); }));
document.getElementById("runBtn").addEventListener("click", () => run(readInputs()));
document.getElementById("demoBtn").addEventListener("click", () => {
  FIELDS.forEach(k => { document.getElementById("n_"+k).value = DEMO[k]; document.getElementById("r_"+k).value = DEMO[k]; });
  run(null);
});
applyLang(); run(null);
</script></body></html>
`
