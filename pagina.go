package main

// Trilingual page for ARA 1432 (EN default, PT, ES).
const Page = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1432 — Interstellar Probe Planner</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 8% -10%,#1e1b4b,transparent),radial-gradient(820px 520px at 112% 112%,#1e1b4b,transparent),#07090f;color:#f1f5f9}
.wrap{max-width:1180px;margin:auto;padding:22px}header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.15);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#e2e8f0;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#818cf8,#38bdf8);color:#0b0f16}
h1{font-size:clamp(30px,5vw,54px);margin:18px 0 4px;letter-spacing:-.02em}.sub{color:#cbd5e1;max-width:760px;line-height:1.55}
.grid{display:grid;grid-template-columns:1.25fr 1fr;gap:18px;margin-top:22px}@media(max-width:880px){.grid{grid-template-columns:1fr}}
.card{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.13);border-radius:26px;padding:22px;backdrop-filter:blur(14px);min-width:0}
h2{margin:2px 0 14px;font-size:19px}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(132px,1fr));gap:12px}
.kpi{background:rgba(255,255,255,.055);border:1px solid rgba(255,255,255,.11);border-radius:20px;padding:14px;min-width:0}
.kpi b{font-size:clamp(20px,3vw,29px);display:block;color:#818cf8;overflow-wrap:anywhere}
.kpi span{color:#a8b6c8;font-size:11px;text-transform:uppercase;letter-spacing:.07em}
.fld{display:block;margin:13px 0}.fld>span:first-child{display:block;color:#cbd5e1;font-size:13px;margin-bottom:6px}
.fldrow{display:flex;gap:10px;align-items:center;flex-wrap:wrap}
input[type=range]{flex:1 1 150px;accent-color:#818cf8;min-width:120px}
input[type=number]{width:104px;border-radius:12px;border:1px solid rgba(255,255,255,.2);background:#0b101c;color:#f1f5f9;padding:9px 10px}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:800;background:linear-gradient(90deg,#818cf8,#38bdf8);color:#0b0f16;cursor:pointer;margin:10px 8px 0 0}
.btn.ghost{background:rgba(255,255,255,.09);color:#f1f5f9;border:1px solid rgba(255,255,255,.2)}
.verdict{margin-top:16px;padding:15px 18px;border-radius:18px;background:linear-gradient(90deg,#1e1b4b,rgba(255,255,255,.05));border:1px solid #818cf8;line-height:1.5}
.row{display:flex;flex-wrap:wrap;gap:8px;justify-content:space-between;padding:11px 14px;border-radius:15px;background:rgba(255,255,255,.055);margin-top:8px}
.note{color:#9fb0c3;font-size:14px;line-height:1.55;margin-top:16px}

</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1432</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="grid">
<section class="card"><h2 data-i18n="hero"></h2>
<svg viewBox="0 0 640 380" style="width:100%;height:auto" role="img">
<g fill="#c7d2fe"><circle cx="60" cy="52" r="3"/><circle cx="180" cy="34" r="2"/><circle cx="330" cy="60" r="3"/><circle cx="470" cy="36" r="2"/><circle cx="580" cy="70" r="3"/><circle cx="120" cy="110" r="2"/><circle cx="540" cy="130" r="2"/></g>
<line x1="40" y1="230" x2="600" y2="230" stroke="#64748b" stroke-width="4"/>
<g stroke="#94a3b8" stroke-width="3">
<path d="M40 230v-26M96 230v-14M152 230v-14M208 230v-26M264 230v-14M320 230v-14M376 230v-26M432 230v-14M488 230v-14M544 230v-26M600 230v-14"/></g>
<g font="600 14px system-ui" fill="#cbd5e1" text-anchor="middle">
<text x="40" y="266">0</text><text x="208" y="266">3 ly</text><text x="376" y="266">6 ly</text><text x="544" y="266">9 ly</text></g>
<circle cx="52" cy="176" r="15" fill="#38bdf8"/><text x="52" y="150" text-anchor="middle" fill="#e0f2fe" font="700 14px system-ui">Sol</text>
<circle cx="288" cy="176" r="12" fill="#818cf8"/><text x="288" y="150" text-anchor="middle" fill="#e0e7ff" font="700 14px system-ui">Proxima</text>
<circle cx="470" cy="176" r="13" fill="#f472b6"/><text x="470" y="150" text-anchor="middle" fill="#fce7f3" font="700 14px system-ui">Tau Ceti</text>
<path d="M52 176 L288 176" stroke="#818cf8" stroke-width="3" stroke-dasharray="7 6"/>
<polygon points="150,300 214,316 150,332 168,316" fill="#f1f5f9"/>
<text x="320" y="362" text-anchor="middle" fill="#a5b4fc" font="600 15px system-ui">the star road, ruled in light-years</text></svg>
<p class="note" data-i18n="herohint"></p></section>
<section class="card"><h2 data-i18n="controls"></h2>
<label class="fld"><span data-i18n="f_beta"></span><span class="fldrow"><input type="range" id="r_beta" min="0.01" max="0.99" step="0.01" value="0.2"><input type="number" id="n_beta" min="0.01" max="0.99" step="0.01" value="0.2"></span></label>
<label class="fld"><span data-i18n="f_distance_ly"></span><span class="fldrow"><input type="range" id="r_distance_ly" min="0.1" max="100" step="0.01" value="4.24"><input type="number" id="n_distance_ly" min="0.1" max="100" step="0.01" value="4.24"></span></label>
<label class="fld"><span data-i18n="f_mass_kg"></span><span class="fldrow"><input type="range" id="r_mass_kg" min="1" max="100000" step="10" value="1000"><input type="number" id="n_mass_kg" min="1" max="100000" step="10" value="1000"></span></label>
<label class="fld"><span data-i18n="f_launch_year"></span><span class="fldrow"><input type="range" id="r_launch_year" min="2026" max="2200" step="1" value="2040"><input type="number" id="n_launch_year" min="2026" max="2200" step="1" value="2040"></span></label>

<button class="btn" id="run" data-i18n="run"></button><button class="btn ghost" id="demobtn" data-i18n="demobtn"></button>
<p id="msg" class="note"></p></section>
</div>
<section class="card" style="margin-top:18px"><h2 data-i18n="results"></h2>
<div class="kpis">
<div class="kpi"><span data-i18n="m_earth_years"></span><b id="k_earth_years">–</b></div>
<div class="kpi"><span data-i18n="m_ship_years"></span><b id="k_ship_years">–</b></div>
<div class="kpi"><span data-i18n="m_gamma"></span><b id="k_gamma">–</b></div>
<div class="kpi"><span data-i18n="m_arrival"></span><b id="k_arrival">–</b></div>
<div class="kpi"><span data-i18n="m_delay"></span><b id="k_delay">–</b></div>
<div class="kpi"><span data-i18n="m_energy_tj"></span><b id="k_energy_tj">–</b></div>
</div>
<div class="verdict" id="verdict"></div>
<h2 style="margin-top:20px" data-i18n="rows"></h2><div id="rows"></div></section>
<p class="note" data-i18n="limits"></p></div>
<script>
const I18N={"en": {"title": "Interstellar Probe Planner", "subtitle": "How long to the nearest stars at a fraction of light speed — Earth-frame years, ship-frame years with time dilation, kinetic energy and signal delay.", "hero": "Star road ruler", "herohint": "The ruler is in light-years. Even at 20% of light speed, Proxima Centauri is a two-decade trip — and the signal home takes 4.24 years.", "controls": "Probe and destination", "run": "Plan the probe", "demobtn": "Load demo", "results": "Flight numbers", "rows": "Nearest destinations at this speed (ship years)", "ok": "Plan updated.", "err": "Invalid values — check the ranges.", "f_beta": "Cruise speed (fraction of c)", "f_distance_ly": "Distance (light-years)", "f_mass_kg": "Probe mass (kg)", "f_launch_year": "Launch year", "m_earth_years": "Earth-frame years", "m_ship_years": "Ship-frame years", "m_gamma": "Gamma factor", "m_arrival": "Arrival year", "m_delay": "Signal delay years", "m_energy_tj": "Kinetic energy TJ", "v_slow": "Verdict: a multi-century crawl at this speed — a message in a bottle, not a mission.", "v_fast": "Verdict: decades-long cruise. Plausible physics, heroic engineering and patience.", "v_relativistic": "Verdict: relativistic cruise — time dilation helps the crew clock, energy does not forgive.", "limits": "Honest limits: constant cruise speed, no acceleration/deceleration phases, no propulsion feasibility, shielding, dust impacts or navigation. Kinetic energy is the bare physics minimum; any real probe needs professional aerospace engineering and decades of technology that does not exist yet."}, "pt": {"title": "Planejador de Sonda Interestelar", "subtitle": "Quanto tempo até as estrelas mais próximas a uma fração da velocidade da luz — anos no referencial da Terra, anos a bordo com dilatação do tempo, energia cinética e atraso do sinal.", "hero": "Régua da estrada estelar", "herohint": "A régua está em anos-luz. Mesmo a 20% da velocidade da luz, Proxima Centauri é uma viagem de duas décadas — e o sinal para casa leva 4,24 anos.", "controls": "Sonda e destino", "run": "Planejar a sonda", "demobtn": "Carregar demo", "results": "Números do voo", "rows": "Destinos mais próximos nesta velocidade (anos a bordo)", "ok": "Plano atualizado.", "err": "Valores inválidos — confira os intervalos.", "f_beta": "Velocidade de cruzeiro (fração de c)", "f_distance_ly": "Distância (anos-luz)", "f_mass_kg": "Massa da sonda (kg)", "f_launch_year": "Ano de lançamento", "m_earth_years": "Anos (Terra)", "m_ship_years": "Anos (a bordo)", "m_gamma": "Fator gama", "m_arrival": "Ano de chegada", "m_delay": "Atraso do sinal (anos)", "m_energy_tj": "Energia cinética TJ", "v_slow": "Veredito: um arrastar de vários séculos nesta velocidade — mensagem na garrafa, não missão.", "v_fast": "Veredito: cruzeiro de décadas. Física plausível, engenharia e paciência heroicas.", "v_relativistic": "Veredito: cruzeiro relativístico — a dilatação ajuda o relógio da tripulação, a energia não perdoa.", "limits": "Limites honestos: velocidade de cruzeiro constante, sem fases de aceleração/desaceleração, sem viabilidade de propulsão, blindagem, impactos de poeira ou navegação. A energia cinética é o mínimo físico nu; qualquer sonda real exige engenharia aeroespacial profissional e décadas de tecnologia que ainda não existe."}, "es": {"title": "Planificador de Sonda Interestelar", "subtitle": "Cuánto se tarda a las estrellas más cercanas a una fracción de la velocidad de la luz — años en el marco terrestre, años a bordo con dilatación temporal, energía cinética y retraso de la señal.", "hero": "Regla del camino estelar", "herohint": "La regla está en años luz. Incluso al 20% de la velocidad de la luz, Próxima Centauri es un viaje de dos décadas — y la señal a casa tarda 4,24 años.", "controls": "Sonda y destino", "run": "Planificar la sonda", "demobtn": "Cargar demo", "results": "Números del vuelo", "rows": "Destinos más cercanos a esta velocidad (años a bordo)", "ok": "Plan actualizado.", "err": "Valores no válidos — revisa los rangos.", "f_beta": "Velocidad de crucero (fracción de c)", "f_distance_ly": "Distancia (años luz)", "f_mass_kg": "Masa de la sonda (kg)", "f_launch_year": "Año de lanzamiento", "m_earth_years": "Años (Tierra)", "m_ship_years": "Años (a bordo)", "m_gamma": "Factor gamma", "m_arrival": "Año de llegada", "m_delay": "Retraso de señal (años)", "m_energy_tj": "Energía cinética TJ", "v_slow": "Veredicto: un arrastre de varios siglos a esta velocidad — mensaje en una botella, no una misión.", "v_fast": "Veredicto: crucero de décadas. Física plausible, ingeniería y paciencia heroicas.", "v_relativistic": "Veredicto: crucero relativista — la dilatación ayuda al reloj de la tripulación, la energía no perdona.", "limits": "Límites honestos: velocidad de crucero constante, sin fases de aceleración/desaceleración, sin viabilidad de propulsión, blindaje, impactos de polvo ni navegación. La energía cinética es el mínimo físico desnudo; cualquier sonda real exige ingeniería aeroespacial profesional y décadas de tecnología que aún no existe."}};
const FIELDS=["beta", "distance_ly", "mass_kg", "launch_year"],METRICS=["earth_years", "ship_years", "gamma", "arrival", "delay", "energy_tj"];
let lang=localStorage.getItem("ara1432-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(function(e){e.textContent=I18N[lang][e.dataset.i18n];});
 document.querySelectorAll("[data-lang]").forEach(function(b){b.classList.toggle("on",b.dataset.lang===lang);});
 if(data)render();}
function render(){const t=I18N[lang];
 METRICS.forEach(function(m){const el=document.getElementById("k_"+m);if(el)el.textContent=(data.metrics[m]===undefined?"–":data.metrics[m]);});
 document.getElementById("verdict").textContent=t[data.verdict]||data.verdict;
 document.getElementById("rows").innerHTML=(data.rows||[]).map(function(r){
   return '<div class="row"><strong>'+r.label+'</strong><span>'+r.value+(r.cls?" · "+(t[r.cls]||r.cls):"")+'</span></div>';}).join("");
 if(window.onData)window.onData(data);}
FIELDS.forEach(function(id){const r=document.getElementById("r_"+id),n=document.getElementById("n_"+id);
 r.addEventListener("input",function(){n.value=r.value;});
 n.addEventListener("input",function(){r.value=n.value;});});
document.querySelectorAll("[data-lang]").forEach(function(b){b.onclick=function(){lang=b.dataset.lang;localStorage.setItem("ara1432-lang",lang);apply();};});
document.getElementById("run").onclick=async function(){try{
 const body={};FIELDS.forEach(function(id){body[id]=parseFloat(document.getElementById("n_"+id).value);});
 const r=await fetch("/api/plan",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(body)});
 if(!r.ok)throw 0;data=await r.json();render();document.getElementById("msg").textContent=I18N[lang].ok;
}catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
document.getElementById("demobtn").onclick=function(){fetch("/api/demo").then(function(r){return r.json();}).then(function(d){data=d;render();});};

fetch("/api/demo").then(function(r){return r.json();}).then(function(d){data=d;apply();});
apply();
</script></body></html>
`
