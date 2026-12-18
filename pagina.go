package main

import "strings"

const i18nJSON = `{"en": {"demo": "Load demo", "details": "Breakdown", "error": "Could not calculate — check the values.", "f_arrival_hour": "Arrival hour", "f_departure_hour": "Departure hour", "f_distance_km": "Distance to beach (km, one way)", "f_mode": "Transport mode", "f_parking_price": "Parking (car)", "f_people": "People", "f_umbrella_price": "Umbrella rental (each)", "f_uv_index": "Peak UV index", "hero_hint": "Tap an hour — the sun moves and the UV index follows.", "loading": "Loading demo…", "local": "Local only · 127.0.0.1 · no cloud", "o_mode_bike": "Bike", "o_mode_bus": "Bus", "o_mode_car": "Car", "r_shade": "Umbrella shade", "r_travel": "Transport (round trip)", "results": "Results", "run": "Calculate", "s_beach_hours": "Beach hours", "s_sunscreen": "Sunscreen rounds / person", "s_total": "Total", "s_travel_min": "Travel min", "s_umbrellas": "Umbrellas", "s_water_l": "Water (L)", "subtitle": "Transport, shade, water and sunscreen — the beach day, planned before the sand.", "title": "Beach Trip Planner", "v_uv_high": "High UV — plan shade and sunscreen", "v_uv_low": "Low UV — easy day", "v_uv_moderate": "Moderate UV — shade breaks", "v_uv_very_high": "Very high UV — avoid midday sun", "verdict": "Verdict", "w_bike_far": "That is far by bike in beach heat — carry extra water or split the ride.", "w_long_drive": "Long drive each way — leave early to beat traffic and heat.", "w_short_stay": "Short stay for the trip: consider a closer beach or a longer day.", "w_uv_high": "UV is high: seek shade 11h–15h, reapply sunscreen every 2 hours and after swimming.", "warnings": "Heads up"}, "es": {"demo": "Cargar demo", "details": "Desglose", "error": "No se pudo calcular — revisa los valores.", "f_arrival_hour": "Hora de llegada", "f_departure_hour": "Hora de salida", "f_distance_km": "Distancia a la playa (km, solo ida)", "f_mode": "Modo de transporte", "f_parking_price": "Aparcamiento (coche)", "f_people": "Personas", "f_umbrella_price": "Alquiler de sombrilla (cada una)", "f_uv_index": "Índice UV máximo", "hero_hint": "Toca una hora — el sol se mueve y el índice UV lo sigue.", "loading": "Cargando demo…", "local": "Solo local · 127.0.0.1 · sin nube", "o_mode_bike": "Bicicleta", "o_mode_bus": "Autobús", "o_mode_car": "Coche", "r_shade": "Sombra de sombrillas", "r_travel": "Transporte (ida y vuelta)", "results": "Resultados", "run": "Calcular", "s_beach_hours": "Horas de playa", "s_sunscreen": "Rondas de protector / persona", "s_total": "Total", "s_travel_min": "Minutos de viaje", "s_umbrellas": "Sombrillas", "s_water_l": "Agua (L)", "subtitle": "Transporte, sombra, agua y protector solar — el día de playa planificado antes de la arena.", "title": "Planificador de Día de Playa", "v_uv_high": "UV alto — planifica sombra y protector", "v_uv_low": "UV bajo — día tranquilo", "v_uv_moderate": "UV moderado — pausas a la sombra", "v_uv_very_high": "UV muy alto — evita el sol del mediodía", "verdict": "Veredicto", "w_bike_far": "Eso es lejos en bicicleta con calor de playa — lleva agua extra o divide el recorrido.", "w_long_drive": "Viaje largo por trayecto — sal temprano para evitar tráfico y calor.", "w_short_stay": "Estancia corta para el viaje: considera una playa más cercana o un día más largo.", "w_uv_high": "UV alto: busca sombra de 11h a 15h, reaplica protector cada 2 horas y después de nadar.", "warnings": "Atención"}, "pt": {"demo": "Carregar demo", "details": "Detalhamento", "error": "Não deu para calcular — confira os valores.", "f_arrival_hour": "Hora de chegada", "f_departure_hour": "Hora de saída", "f_distance_km": "Distância até a praia (km, só ida)", "f_mode": "Modo de transporte", "f_parking_price": "Estacionamento (carro)", "f_people": "Pessoas", "f_umbrella_price": "Aluguel do guarda-sol (cada)", "f_uv_index": "Índice UV máximo", "hero_hint": "Toque numa hora — o sol se move e o índice UV acompanha.", "loading": "Carregando demo…", "local": "Só local · 127.0.0.1 · sem nuvem", "o_mode_bike": "Bicicleta", "o_mode_bus": "Ônibus", "o_mode_car": "Carro", "r_shade": "Sombra dos guarda-sóis", "r_travel": "Transporte (ida e volta)", "results": "Resultados", "run": "Calcular", "s_beach_hours": "Horas de praia", "s_sunscreen": "Rodadas de protetor / pessoa", "s_total": "Total", "s_travel_min": "Minutos de viagem", "s_umbrellas": "Guarda-sóis", "s_water_l": "Água (L)", "subtitle": "Transporte, sombra, água e protetor solar — o dia de praia planejado antes da areia.", "title": "Planejador de Dia de Praia", "v_uv_high": "UV alto — planeje sombra e protetor", "v_uv_low": "UV baixo — dia tranquilo", "v_uv_moderate": "UV moderado — pausas na sombra", "v_uv_very_high": "UV muito alto — evite o sol do meio-dia", "verdict": "Veredito", "w_bike_far": "Isso é longe de bicicleta no calor da praia — leve água extra ou divida o pedal.", "w_long_drive": "Viagem longa por trecho — saia cedo para fugir do trânsito e do calor.", "w_short_stay": "Estadia curta para a viagem: considere uma praia mais perto ou um dia mais longo.", "w_uv_high": "UV alto: procure sombra das 11h às 15h, reaplique protetor a cada 2 horas e após nadar.", "warnings": "Atenção"}}`

const pageTemplate = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 1828 — Beach Trip Planner</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,'Segoe UI',sans-serif;background:#070b14;color:#eef4ff;min-height:100vh}
body::before{content:'';position:fixed;inset:0;background:radial-gradient(720px 420px at 12% -6%,#fde68a33,transparent 60%),radial-gradient(640px 420px at 96% 108%,#38bdf822,transparent 60%),linear-gradient(160deg,#0a1020,#070b14 55%,#0b0f1c);z-index:-1}
.wrap{max-width:1180px;margin:0 auto;padding:22px 18px 44px}
.top{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.brand{display:flex;gap:14px;align-items:center;flex-wrap:wrap}
.logo{width:54px;height:54px;border-radius:16px;background:linear-gradient(140deg,#fde68a,#38bdf8);display:grid;place-items:center;font-weight:900;color:#0a0f1a;font-size:15px;box-shadow:0 10px 30px #fde68a44}
h1{font-size:clamp(24px,4vw,38px);margin:0;letter-spacing:-.02em}
.sub{color:#a9bad6;margin:4px 0 0;max-width:640px}
.pills{display:flex;gap:8px;flex-wrap:wrap}
.pill{border:1px solid #ffffff2e;background:#ffffff14;color:#dbe7ff;border-radius:999px;padding:8px 16px;cursor:pointer;font-weight:700;backdrop-filter:blur(8px)}
.pill.on{background:#fde68a;color:#0a0f1a;border-color:transparent}
.grid{display:grid;gap:18px;margin-top:20px}
.layout-a .grid{grid-template-columns:1fr}.layout-a .cols{display:grid;grid-template-columns:repeat(auto-fit,minmax(300px,1fr));gap:18px}
.layout-b .grid{grid-template-columns:minmax(300px,5fr) minmax(300px,6fr)}
.layout-c .grid{grid-template-columns:minmax(300px,6fr) minmax(280px,5fr)}
.layout-d .grid{grid-template-columns:minmax(320px,6fr) minmax(280px,5fr)}
@media(max-width:820px){.grid{grid-template-columns:1fr!important}}
.card{background:#ffffff10;border:1px solid #ffffff22;border-radius:24px;padding:20px;backdrop-filter:blur(14px);box-shadow:0 18px 44px #00000055;min-width:0}
.card h2{margin:0 0 14px;font-size:17px;letter-spacing:.04em;text-transform:uppercase;color:#fde68a}
.fields{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:12px}
label{font-size:13px;color:#b9c9e4;display:flex;flex-direction:column;gap:6px}
input,select,textarea{background:#0a1222cc;border:1px solid #ffffff2a;border-radius:12px;color:#fff;padding:10px 12px;font-size:15px;width:100%}
textarea{font-family:ui-monospace,monospace;font-size:12.5px;min-height:150px}
.btns{display:flex;gap:10px;flex-wrap:wrap;margin-top:16px}
.btn{background:linear-gradient(135deg,#fde68a,#38bdf8);color:#0a0f1a;border:0;border-radius:999px;padding:12px 24px;font-weight:900;cursor:pointer;font-size:15px}
.btn.ghost{background:#ffffff14;color:#e6efff;border:1px solid #ffffff2e}
.stats{display:grid;grid-template-columns:repeat(auto-fit,minmax(128px,1fr));gap:12px}
.stat{background:#0a1222aa;border:1px solid #ffffff1e;border-radius:18px;padding:14px}
.stat b{display:block;font-size:clamp(22px,3vw,32px);color:#fde68a;letter-spacing:-.02em;overflow-wrap:anywhere}
.stat span{font-size:12px;color:#a9bad6;text-transform:uppercase;letter-spacing:.05em}
table{width:100%;border-collapse:collapse;font-size:14px}td,th{padding:8px 6px;border-bottom:1px solid #ffffff18;text-align:left;overflow-wrap:anywhere}
.warn{background:#f59e0b22;border:1px solid #f59e0b66;border-radius:14px;padding:10px 14px;margin-top:10px;font-size:14px}
.verdict{font-size:19px;font-weight:800;color:#38bdf8;margin:6px 0}
.hint{color:#93a7c8;font-size:13px;margin-top:10px}
footer{color:#7e92b5;font-size:13px;margin-top:24px;display:flex;gap:10px;flex-wrap:wrap;justify-content:space-between}
.sky{position:relative;height:300px;border-radius:18px;overflow:hidden;background:linear-gradient(#0b2a4a,#155e8a 55%,#38bdf8)}
.sun{position:absolute;width:64px;height:64px;border-radius:50%;background:#fde68a;box-shadow:0 0 44px #fde68a;left:8%;top:52%;transition:all .4s ease}
.sand{position:absolute;left:0;right:0;bottom:0;height:74px;background:linear-gradient(#f3d9a0,#e5c07a)}
.wave{position:absolute;left:-10%;right:-10%;bottom:58px;height:26px;background:#38bdf8aa;border-radius:50%;animation:wave 3.2s ease-in-out infinite alternate}
@keyframes wave{from{transform:translateX(-14px)}to{transform:translateX(14px)}}
.umb{position:absolute;bottom:56px;width:110px;height:56px;border-radius:110px 110px 0 0}
.umb::after{content:'';position:absolute;left:52px;top:52px;width:5px;height:64px;background:#7c4a21;transform:rotate(8deg)}
.u1{left:12%;background:#fde68a}.u2{left:42%;background:#38bdf8}.u3{left:70%;background:#f9a8d4}
.hours{display:flex;gap:7px;flex-wrap:wrap;margin-top:14px}
.hours button{border:1px solid #ffffff2e;background:#ffffff14;color:#e6efff;border-radius:999px;padding:7px 13px;cursor:pointer;font-weight:700}
.hours button.on{background:#fde68a;color:#0a0f1a}</style></head>
<body class="layout-b"><div class="wrap">
<header class="top"><div class="brand"><div class="logo">ARA<br>1828</div>
<div><h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p></div></div>
<nav class="pills"><button class="pill" data-lang="en">EN</button><button class="pill" data-lang="pt">PT</button><button class="pill" data-lang="es">ES</button></nav></header>
<div class="grid"><div><section class="card shore"><h2 data-i18n="hero_hint"></h2>
<div class="sky"><div class="sun" id="sun"></div>
<div class="umb u1"></div><div class="umb u2"></div><div class="umb u3"></div>
<div class="sand"></div><div class="wave"></div></div>
<div class="hours" id="hours"></div>
<p class="hint" id="uvNow"></p></section></div><div style="display:grid;gap:18px"><section class="card"><h2 data-i18n="run"></h2><div class="fields"><label><span data-i18n="f_people"></span><input type="number" step="any" data-field="people" id="f_people" value="3"></label>
<label><span data-i18n="f_distance_km"></span><input type="number" step="any" data-field="distance_km" id="f_distance_km" value="24"></label>
<label><span data-i18n="f_mode"></span><select data-field="mode" id="f_mode"><option value="car" data-i18n="o_mode_car"></option><option value="bus" data-i18n="o_mode_bus"></option><option value="bike" data-i18n="o_mode_bike"></option></select></label>
<label><span data-i18n="f_uv_index"></span><input type="number" step="any" data-field="uv_index" id="f_uv_index" value="8"></label>
<label><span data-i18n="f_arrival_hour"></span><input type="number" step="any" data-field="arrival_hour" id="f_arrival_hour" value="10"></label>
<label><span data-i18n="f_departure_hour"></span><input type="number" step="any" data-field="departure_hour" id="f_departure_hour" value="16"></label>
<label><span data-i18n="f_umbrella_price"></span><input type="number" step="any" data-field="umbrella_price" id="f_umbrella_price" value="15"></label>
<label><span data-i18n="f_parking_price"></span><input type="number" step="any" data-field="parking_price" id="f_parking_price" value="12"></label></div>
<div class="btns"><button class="btn" id="run" data-i18n="run"></button>
<button class="btn ghost" id="demo" data-i18n="demo"></button></div></section><section class="card"><h2 data-i18n="results"></h2>
<div class="verdict" id="verdict"></div><div class="stats" id="stats"></div>
<h2 style="margin-top:20px" data-i18n="details"></h2>
<table><tbody id="rows"></tbody></table><div id="warns"></div></section></div></div>
<footer><span data-i18n="local"></span><span>ara1828 · 127.0.0.1:18280</span></footer>
</div><script>
const I18N = @@I18N@@;
let lang = localStorage.getItem('ara1828-lang') || 'en';
if (!I18N[lang]) lang = 'en';
let last = null;
const $ = s => document.querySelector(s);
function t(k){ return (I18N[lang] && I18N[lang][k]) || I18N.en[k] || k; }
function applyLang(){
  document.documentElement.lang = lang === 'pt' ? 'pt-BR' : lang;
  document.querySelectorAll('[data-i18n]').forEach(el => { el.textContent = t(el.dataset.i18n); });
  document.querySelectorAll('.pill[data-lang]').forEach(b => b.classList.toggle('on', b.dataset.lang === lang));
  if (last) render(last);
}
document.querySelectorAll('.pill[data-lang]').forEach(b => b.addEventListener('click', () => {
  lang = b.dataset.lang; localStorage.setItem('ara1828-lang', lang); applyLang();
}));
function collect(){
  const body = {};
  document.querySelectorAll('[data-field]').forEach(el => {
    const k = el.dataset.field;
    if (el.dataset.type === 'json') { try { Object.assign(body, JSON.parse(el.value)); } catch(e){} }
    else if (el.type === 'checkbox') body[k] = el.checked;
    else if (el.tagName === 'SELECT') body[k] = el.value;
    else body[k] = parseFloat(el.value);
  });
  return body;
}
function fmt(v){
  if (typeof v !== 'number') return String(v);
  return Number.isInteger(v) ? String(v) : v.toFixed(2).replace(/0+$/,'').replace(/\.$/,'');
}
function render(r){
  last = r;
  const st = $('#stats'); st.innerHTML = '';
  Object.keys(r.stats).forEach(k => {
    const d = document.createElement('div'); d.className = 'stat';
    d.innerHTML = '<b></b><span></span>';
    d.querySelector('b').textContent = fmt(r.stats[k]);
    d.querySelector('span').textContent = t('s_' + k);
    st.appendChild(d);
  });
  $('#verdict').textContent = t('v_' + r.verdict);
  const tb = $('#rows'); tb.innerHTML = '';
  (r.rows || []).forEach(row => {
    const tr = document.createElement('tr');
    row.forEach((c, i) => {
      const td = document.createElement('td');
      td.textContent = (i === 0 && I18N.en['r_' + c]) ? t('r_' + c) : fmt(c);
      tr.appendChild(td);
    });
    tb.appendChild(tr);
  });
  const w = $('#warns'); w.innerHTML = '';
  (r.warnings || []).forEach(code => {
    const d = document.createElement('div'); d.className = 'warn'; d.textContent = t('w_' + code); w.appendChild(d);
  });
  if (window.onResult) window.onResult(r);
}
async function post(){
  try {
    const res = await fetch('/api/plan', {method:'POST', headers:{'Content-Type':'application/json'}, body: JSON.stringify(collect())});
    render(await res.json());
  } catch(e){ $('#verdict').textContent = t('error'); }
}
async function demo(){
  try { const res = await fetch('/api/demo'); render(await res.json()); }
  catch(e){ $('#verdict').textContent = t('error'); }
}
$('#run').addEventListener('click', post);
$('#demo').addEventListener('click', demo);
applyLang(); demo();
const hours=document.getElementById('hours'), sun=document.getElementById('sun');
for(let h=8;h<=18;h++){const b=document.createElement('button');b.textContent=h+'h';
 b.addEventListener('click',()=>{document.querySelectorAll('.hours button').forEach(x=>x.classList.remove('on'));
  b.classList.add('on');const f=(h-8)/10;
  sun.style.left=(4+f*86)+'%';sun.style.top=(56-Math.sin(Math.PI*f)*42)+'%';
  const peak=parseFloat(document.getElementById('f_uv_index').value)||8;
  const uv=peak*Math.exp(-Math.pow(h-13,2)/8);
  document.getElementById('uvNow').textContent=h+'h · UV '+uv.toFixed(1);
  document.getElementById('f_arrival_hour').value=h;});
 hours.appendChild(b);}
</script></body></html>
`

func paginaHTML() string {
	return strings.Replace(pageTemplate, "@@I18N@@", i18nJSON, 1)
}
