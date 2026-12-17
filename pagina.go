package main

const paginaHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 1040 — Wind Energy Monitor</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:Inter,system-ui,-apple-system,"Segoe UI",sans-serif;background:radial-gradient(1000px 520px at 85% -10%,#0e3a4d 0,transparent 55%),radial-gradient(800px 500px at -10% 30%,#123 0,transparent 50%),#04141d;color:#e8fbff}
.wrap{max-width:1180px;margin:0 auto;padding:22px 18px 44px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.brand{display:flex;gap:14px;align-items:center;flex-wrap:wrap;min-width:0}
.logo{width:54px;height:54px;border-radius:16px;background:linear-gradient(145deg,#083344,#0e7490);display:grid;place-items:center;font-size:28px;box-shadow:0 0 32px #22d3ee55}
h1{margin:0;font-size:clamp(24px,4vw,38px);letter-spacing:-.02em}h1 span{color:#22d3ee}
.sub{color:#9fd8e8;margin:4px 0 0;max-width:640px}
.lang{display:flex;gap:6px;background:#ffffff14;border:1px solid #67e8f933;padding:5px;border-radius:999px;flex-wrap:wrap}
.lang button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#c9f2fb;cursor:pointer;font-weight:700}
.lang button.on{background:#22d3ee;color:#04222e}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,230px),1fr));gap:14px;margin:20px 0}
.card{background:linear-gradient(160deg,#ffffff17,#ffffff08);border:1px solid #67e8f92b;border-radius:22px;padding:18px;backdrop-filter:blur(10px);min-width:0}
.k{color:#8fd8e8;font-size:12px;text-transform:uppercase;letter-spacing:.12em;font-weight:700}
.big{font-size:clamp(34px,5vw,52px);font-weight:850;line-height:1.05;margin:6px 0}.big small{font-size:18px;color:#8fd8e8}
.hero{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,340px),1fr));gap:14px}
.scene{position:relative;min-height:340px;overflow:hidden;border-radius:22px;border:1px solid #67e8f92b;background:linear-gradient(#062b3d 0%,#0a4258 55%,#06202b 56%,#041a12 100%)}
.hill{position:absolute;left:-10%;right:-10%;bottom:-70px;height:170px;background:radial-gradient(ellipse at 30% 0,#14532d,#052e22 70%);border-radius:50%}
.turb{position:absolute;bottom:52px;width:90px;text-align:center;cursor:pointer;background:none;border:0;color:#dff7ff}
.turb .mast{width:6px;height:96px;background:linear-gradient(#e0f7ff,#7dd3fc);margin:-4px auto 0;border-radius:4px}
.rotor{width:84px;height:84px;margin:0 auto;position:relative;animation:spin 3s linear infinite;transform-origin:50% 50%}
.blade{position:absolute;left:50%;top:50%;width:9px;height:42px;background:linear-gradient(#fff,#a5f3fc);border-radius:9px 9px 2px 2px;transform-origin:50% 0}
.blade:nth-child(1){transform:translate(-50%,0) rotate(180deg)}
.blade:nth-child(2){transform:translate(-50%,0) rotate(300deg)}
.blade:nth-child(3){transform:translate(-50%,0) rotate(60deg)}
.hub{position:absolute;left:50%;top:50%;width:15px;height:15px;background:#22d3ee;border-radius:50%;transform:translate(-50%,-50%);box-shadow:0 0 16px #22d3ee}
@keyframes spin{to{transform:rotate(360deg)}}
.turb.sel .hub{background:#facc15;box-shadow:0 0 20px #facc15}
.turb.stop .rotor{animation-play-state:paused;opacity:.55}
.tlabel{font-size:11px;font-weight:800;background:#0008;border-radius:999px;padding:2px 8px;display:inline-block;margin-top:4px}
input[type=range]{width:100%;accent-color:#22d3ee;height:34px}
.pills{display:flex;gap:8px;flex-wrap:wrap;margin:10px 0}
.pills button{border:1px solid #67e8f955;background:#ffffff10;color:#e8fbff;border-radius:999px;padding:9px 15px;cursor:pointer;font-weight:700}
.pills button.on{background:#22d3ee;color:#04222e;border-color:#22d3ee}
.tgrid{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,200px),1fr));gap:12px;margin-top:14px}
.tcard{text-align:left;cursor:pointer;color:inherit;font:inherit}
.tcard.sel{outline:2px solid #facc15}
.bar{height:10px;background:#ffffff1c;border-radius:99px;overflow:hidden;margin:10px 0}.bar i{display:block;height:100%;background:linear-gradient(90deg,#0e7490,#22d3ee,#a5f3fc);border-radius:99px}
.alert{display:flex;gap:10px;flex-wrap:wrap;padding:11px 13px;border-radius:14px;background:#ffffff0d;margin:8px 0;border-left:4px solid #38bdf8}
.alert.critical{border-color:#fb7185}.alert.warning{border-color:#fbbf24}
.tag{font-size:11px;font-weight:850;text-transform:uppercase;letter-spacing:.08em}
.muted{color:#9fd8e8}.row{display:flex;justify-content:space-between;gap:12px;flex-wrap:wrap}
footer{color:#7fb6c6;margin-top:24px;line-height:1.55}
@media(max-width:560px){.scene{min-height:300px}.turb{width:64px}.rotor{width:60px;height:60px}.blade{height:30px}.turb .mast{height:70px}}
</style>
</head>
<body>
<div class="wrap">
<header>
  <div class="brand"><div class="logo">✦</div><div>
    <h1>ARA 1040 <span data-i18n="title">Wind Energy Monitor</span></h1>
    <p class="sub" data-i18n="subtitle">Wind-farm indicators and alerts, computed locally from your readings.</p>
  </div></div>
  <nav class="lang" aria-label="Language">
    <button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button>
  </nav>
</header>

<section class="grid">
  <div class="card"><div class="k" data-i18n="fleetPower">Fleet power</div><div class="big"><span id="power">–</span><small> MW</small></div><div class="muted" id="installed"></div></div>
  <div class="card"><div class="k" data-i18n="capacity">Capacity factor</div><div class="big"><span id="cf">–</span><small>%</small></div><div class="muted" data-i18n="capacityHint">of installed capacity, right now</div></div>
  <div class="card"><div class="k" data-i18n="avgWind">Average wind</div><div class="big"><span id="wind">–</span><small> m/s</small></div><div class="muted" id="maxwind"></div></div>
  <div class="card"><div class="k" data-i18n="alerts">Alerts</div><div class="big" id="alertcount">–</div><div class="muted" id="alertmix"></div></div>
</section>

<section class="hero">
  <div class="scene" id="scene"><div class="hill"></div></div>
  <div class="card">
    <div class="k" data-i18n="selected">Selected turbine</div>
    <h2 id="selname" style="margin:6px 0">–</h2>
    <div class="row"><span data-i18n="windFor">Wind speed for this turbine</span><strong><span id="selwind">–</span> m/s</strong></div>
    <input type="range" id="slider" min="0" max="30" step="0.1" value="11">
    <div class="row muted"><span>0</span><span data-i18n="cutin">cut-in 3</span><span data-i18n="rated">rated 12</span><span data-i18n="cutout">cut-out 25</span><span>30</span></div>
    <div class="k" style="margin-top:14px" data-i18n="status">Status</div>
    <div class="pills" id="statuspills">
      <button data-status="online" data-i18n="online">Online</button>
      <button data-status="offline" data-i18n="offline">Offline</button>
      <button data-status="maintenance" data-i18n="maintenance">Maintenance</button>
    </div>
    <div class="pills"><button id="applyall" data-i18n="applyAll">Apply this wind to all turbines</button>
    <button id="reset" data-i18n="reset">Reset demo fleet</button></div>
    <p class="muted" id="selinfo"></p>
    <p class="muted" data-i18n="how">Drag the slider past 25 m/s to see the protective cut-out shutdown, or below 3 m/s for cut-in. Everything is recalculated by the local API.</p>
  </div>
</section>

<h2 data-i18n="fleet">Fleet</h2>
<section class="tgrid" id="tgrid"></section>

<h2 data-i18n="alertsTitle">Alerts, most severe first</h2>
<section class="card" id="alerts"></section>

<footer>
  <p data-i18n="limits">Honest limits: a local indicator and alert helper over readings you supply. It does not replace a SCADA system, grid operator, or qualified technician, and it never controls a real turbine.</p>
  <p data-i18n="privacy">Private by design: runs only on 127.0.0.1, no network, no telemetry, fictional demo data.</p>
</footer>
</div>
<script>
var I18N = {
en: {title:"Wind Energy Monitor",subtitle:"Wind-farm indicators and alerts, computed locally from your readings.",fleetPower:"Fleet power",capacity:"Capacity factor",capacityHint:"of installed capacity, right now",avgWind:"Average wind",alerts:"Alerts",selected:"Selected turbine",windFor:"Wind speed for this turbine",cutin:"cut-in 3",rated:"rated 12",cutout:"cut-out 25",status:"Status",online:"Online",offline:"Offline",maintenance:"Maintenance",applyAll:"Apply this wind to all turbines",reset:"Reset demo fleet",how:"Drag the slider past 25 m/s to see the protective cut-out shutdown, or below 3 m/s for cut-in. Everything is recalculated by the local API.",fleet:"Fleet",alertsTitle:"Alerts, most severe first",limits:"Honest limits: a local indicator and alert helper over readings you supply. It does not replace a SCADA system, grid operator, or qualified technician, and it never controls a real turbine.",privacy:"Private by design: runs only on 127.0.0.1, no network, no telemetry, fictional demo data.",installed:"installed",maxWind:"max",critical:"critical",warning:"warning",info:"info",noAlerts:"No alerts. The whole fleet is inside its operating envelope.",generating:"Generating",ratedState:"At rated power",belowCutIn:"Below cut-in",cutOutState:"Cut-out shutdown",offlineState:"Offline",maintenanceState:"Maintenance",availability:"availability",energy24:"MWh in 24 h if constant",ofRated:"of rated"},
pt: {title:"Monitor de Energia Eólica",subtitle:"Indicadores e alertas do parque eólico, calculados localmente a partir das suas leituras.",fleetPower:"Potência da frota",capacity:"Fator de capacidade",capacityHint:"da capacidade instalada, agora",avgWind:"Vento médio",alerts:"Alertas",selected:"Turbina selecionada",windFor:"Velocidade do vento nesta turbina",cutin:"cut-in 3",rated:"nominal 12",cutout:"cut-out 25",status:"Estado",online:"Online",offline:"Offline",maintenance:"Manutenção",applyAll:"Aplicar este vento a todas as turbinas",reset:"Restaurar frota de demonstração",how:"Arraste o controle além de 25 m/s para ver a parada de proteção cut-out, ou abaixo de 3 m/s para o cut-in. Tudo é recalculado pela API local.",fleet:"Frota",alertsTitle:"Alertas, mais graves primeiro",limits:"Limites honestos: um ajudante local de indicadores e alertas sobre leituras que você fornece. Não substitui um sistema SCADA, o operador da rede ou um técnico qualificado, e nunca controla uma turbina real.",privacy:"Privado por desenho: roda só em 127.0.0.1, sem rede, sem telemetria, dados de demonstração fictícios.",installed:"instalados",maxWind:"máx.",critical:"crítico",warning:"aviso",info:"info",noAlerts:"Sem alertas. Toda a frota está dentro da faixa de operação.",generating:"Gerando",ratedState:"Na potência nominal",belowCutIn:"Abaixo do cut-in",cutOutState:"Parada cut-out",offlineState:"Offline",maintenanceState:"Manutenção",availability:"disponibilidade",energy24:"MWh em 24 h se constante",ofRated:"do nominal"},
es: {title:"Monitor de Energía Eólica",subtitle:"Indicadores y alertas del parque eólico, calculados localmente a partir de tus lecturas.",fleetPower:"Potencia de la flota",capacity:"Factor de capacidad",capacityHint:"de la capacidad instalada, ahora",avgWind:"Viento medio",alerts:"Alertas",selected:"Turbina seleccionada",windFor:"Velocidad del viento en esta turbina",cutin:"cut-in 3",rated:"nominal 12",cutout:"cut-out 25",status:"Estado",online:"En línea",offline:"Desconectada",maintenance:"Mantenimiento",applyAll:"Aplicar este viento a todas las turbinas",reset:"Restablecer flota de demostración",how:"Arrastra el control más allá de 25 m/s para ver la parada de protección cut-out, o por debajo de 3 m/s para el cut-in. Todo se recalcula con la API local.",fleet:"Flota",alertsTitle:"Alertas, más graves primero",limits:"Límites honestos: un ayudante local de indicadores y alertas sobre lecturas que tú proporcionas. No sustituye un sistema SCADA, al operador de red ni a un técnico cualificado, y nunca controla una turbina real.",privacy:"Privado por diseño: funciona solo en 127.0.0.1, sin red, sin telemetría, datos de demostración ficticios.",installed:"instalados",maxWind:"máx.",critical:"crítica",warning:"aviso",info:"info",noAlerts:"Sin alertas. Toda la flota está dentro de su rango de operación.",generating:"Generando",ratedState:"A potencia nominal",belowCutIn:"Bajo el cut-in",cutOutState:"Parada cut-out",offlineState:"Desconectada",maintenanceState:"Mantenimiento",availability:"disponibilidad",energy24:"MWh en 24 h si es constante",ofRated:"del nominal"}
};
var lang = localStorage.getItem("ara1040-lang") || "en";
if (!I18N[lang]) lang = "en";
var fleet = null, summary = null, selected = "T01";
function t(k){ return I18N[lang][k] || k; }
function stateLabel(s){ return {generating:t("generating"),rated:t("ratedState"),below_cut_in:t("belowCutIn"),cut_out:t("cutOutState"),offline:t("offlineState"),maintenance:t("maintenanceState")}[s] || s; }
function applyLang(){
  document.documentElement.lang = lang === "pt" ? "pt-BR" : lang;
  document.title = "ARA 1040 — " + t("title");
  document.querySelectorAll("[data-i18n]").forEach(function(el){ el.textContent = t(el.getAttribute("data-i18n")); });
  document.querySelectorAll("[data-lang]").forEach(function(b){ b.classList.toggle("on", b.getAttribute("data-lang")===lang); });
  if (summary) render();
}
document.querySelectorAll("[data-lang]").forEach(function(b){
  b.addEventListener("click", function(){ lang = b.getAttribute("data-lang"); localStorage.setItem("ara1040-lang", lang); applyLang(); });
});
function payload(){
  return {turbines: fleet.map(function(x){ return {id:x.id,name:x.name,rated_kw:x.rated_kw,cut_in_ms:x.cut_in_ms,rated_ms:x.rated_ms,cut_out_ms:x.cut_out_ms,wind_ms:x.wind_ms,status:x.status,vibration_mm_s:x.vibration_mm_s||0,temp_c:x.temp_c||0}; })};
}
var timer = null;
function recalc(){
  clearTimeout(timer);
  timer = setTimeout(function(){
    fetch("/api/monitor",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(payload())})
      .then(function(r){return r.json();}).then(function(s){ summary=s; render(); });
  }, 60);
}
function sel(){ return fleet.filter(function(x){return x.id===selected;})[0]; }
function render(){
  var s = summary; if(!s) return;
  document.getElementById("power").textContent = s.power_mw.toFixed(2);
  document.getElementById("installed").textContent = s.installed_kw.toLocaleString() + " kW " + t("installed") + " · " + s.availability_pct.toFixed(0) + "% " + t("availability") + " · " + (s.energy_24h_kwh_if_constant/1000).toFixed(1) + " " + t("energy24");
  document.getElementById("cf").textContent = s.capacity_factor_pct.toFixed(1);
  document.getElementById("wind").textContent = s.avg_wind_ms.toFixed(1);
  document.getElementById("maxwind").textContent = t("maxWind") + " " + s.max_wind_ms.toFixed(1) + " m/s";
  document.getElementById("alertcount").textContent = s.alerts.length;
  document.getElementById("alertmix").textContent = s.alert_counts.critical + " " + t("critical") + " · " + s.alert_counts.warning + " " + t("warning") + " · " + s.alert_counts.info + " " + t("info");
  var cur = sel(), curR = s.turbines.filter(function(x){return x.id===selected;})[0];
  document.getElementById("selname").textContent = cur.id + " · " + cur.name;
  document.getElementById("selwind").textContent = Number(cur.wind_ms).toFixed(1);
  var slider = document.getElementById("slider");
  if (document.activeElement !== slider) slider.value = cur.wind_ms;
  document.querySelectorAll("#statuspills button").forEach(function(b){ b.classList.toggle("on", b.getAttribute("data-status")===cur.status); });
  document.getElementById("selinfo").textContent = curR.power_kw.toFixed(0) + " kW · " + curR.capacity_factor_pct.toFixed(0) + "% " + t("ofRated") + " · " + stateLabel(curR.state);
  // scene: first five turbines on the ridge
  var scene = document.getElementById("scene");
  scene.querySelectorAll(".turb").forEach(function(el){el.remove();});
  s.turbines.slice(0,5).forEach(function(x,i){
    var b = document.createElement("button");
    b.className = "turb" + (x.id===selected?" sel":"") + (x.power_kw>0?"":" stop");
    b.style.left = (4 + i*19) + "%";
    b.style.bottom = (44 + (i%2)*26) + "px";
    var dur = x.power_kw>0 ? Math.max(0.7, 6 - x.wind_ms*0.35) : 3;
    b.innerHTML = '<div class="rotor" style="animation-duration:'+dur+'s"><div class="blade"></div><div class="blade"></div><div class="blade"></div><div class="hub"></div></div><div class="mast"></div><span class="tlabel">'+x.id+" "+x.power_kw.toFixed(0)+' kW</span>';
    b.addEventListener("click", function(){ selected=x.id; render(); });
    scene.appendChild(b);
  });
  var tg = document.getElementById("tgrid"); tg.innerHTML = "";
  s.turbines.forEach(function(x){
    var c = document.createElement("button");
    c.className = "card tcard" + (x.id===selected?" sel":"");
    c.innerHTML = '<div class="row"><strong>'+x.id+'</strong><span class="muted">'+x.wind_ms.toFixed(1)+' m/s</span></div><div class="big" style="font-size:30px">'+x.power_kw.toFixed(0)+'<small> kW</small></div><div class="bar"><i style="width:'+Math.min(100,x.capacity_factor_pct)+'%"></i></div><div class="muted">'+stateLabel(x.state)+" · "+x.capacity_factor_pct.toFixed(0)+"% "+t("ofRated")+"</div>";
    c.addEventListener("click", function(){ selected=x.id; render(); });
    tg.appendChild(c);
  });
  var al = document.getElementById("alerts"); al.innerHTML = "";
  if (!s.alerts.length) al.innerHTML = "<p class='muted'>"+t("noAlerts")+"</p>";
  s.alerts.forEach(function(a){
    var d = document.createElement("div"); d.className = "alert " + a.level;
    d.innerHTML = '<span class="tag">'+t(a.level)+'</span><span>'+a.message+'</span>';
    al.appendChild(d);
  });
}
document.getElementById("slider").addEventListener("input", function(e){ sel().wind_ms = parseFloat(e.target.value); document.getElementById("selwind").textContent = Number(sel().wind_ms).toFixed(1); recalc(); });
document.querySelectorAll("#statuspills button").forEach(function(b){
  b.addEventListener("click", function(){ sel().status = b.getAttribute("data-status"); recalc(); });
});
document.getElementById("applyall").addEventListener("click", function(){ var w = sel().wind_ms; fleet.forEach(function(x){x.wind_ms=w;}); recalc(); });
document.getElementById("reset").addEventListener("click", load);
function load(){
  fetch("/api/demo").then(function(r){return r.json();}).then(function(s){
    summary = s; fleet = s.turbines.map(function(x){ return Object.assign({}, x); }); selected = fleet[0].id; applyLang();
  });
}
applyLang(); load();
</script>
</body>
</html>
`
