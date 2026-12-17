package main

// Trilingual page for ARA 1188 (EN default, PT, ES).
const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1188 — Loneliness Support</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 12% -10%,#831843,transparent),radial-gradient(760px 520px at 105% 110%,#500724,transparent),#1c0512;color:#fff0f6;min-height:100vh}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:12px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.18);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#fff0f6;font-weight:800;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#ff2e88,#ffb3d1);color:#111827}
h1{font-size:clamp(30px,5vw,54px);margin:16px 0 4px;line-height:1.05}
.sub{color:#f3b8d0;max-width:760px;line-height:1.55}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.15);border-radius:26px;padding:22px;backdrop-filter:blur(14px);margin-top:18px;box-shadow:0 18px 50px rgba(0,0,0,.35)}
.metrics{display:grid;grid-template-columns:repeat(auto-fit,minmax(200px,1fr));gap:14px}
.metric{border-radius:22px;padding:18px;background:linear-gradient(145deg,rgba(255,255,255,.10),rgba(255,255,255,.03));border:1px solid rgba(255,255,255,.14)}
.metric b{font-size:clamp(30px,4vw,44px);display:block;color:#ff2e88;overflow-wrap:anywhere}
.metric span{color:#f3b8d0}
.row{display:flex;flex-wrap:wrap;gap:8px 14px;justify-content:space-between;padding:13px 16px;border-radius:16px;background:rgba(255,255,255,.06);margin-top:10px;border-left:5px solid #ff2e88}
textarea{width:100%;min-height:150px;border-radius:16px;border:1px solid rgba(255,255,255,.22);background:rgba(0,0,0,.35);color:#fff0f6;padding:14px;font-family:ui-monospace,monospace}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:900;background:linear-gradient(90deg,#ff2e88,#ffb3d1);color:#111827;cursor:pointer;margin:12px 8px 0 0}
.btn.ghost{background:rgba(255,255,255,.10);color:#fff0f6;border:1px solid rgba(255,255,255,.25)}
.note{color:#f3b8d0;font-size:14px;line-height:1.6;margin-top:16px}
.balloons{position:relative;height:150px;margin-top:8px}.b{position:absolute;border-radius:50% 50% 50% 50%/55% 55% 45% 45%;animation:float 5s ease-in-out infinite alternate}.b:after{content:'';position:absolute;left:50%;top:100%;width:2px;height:52px;background:rgba(255,255,255,.45)}.b1{left:6%;top:8px;width:86px;height:104px;background:radial-gradient(circle at 32% 28%,#ffd6e8,#ff2e88 65%)}.b2{left:24%;top:34px;width:62px;height:76px;background:radial-gradient(circle at 32% 28%,#fff,#f472b6 65%);animation-delay:-1s}.b3{left:46%;top:2px;width:98px;height:118px;background:radial-gradient(circle at 32% 28%,#ffe4f1,#e11d78 65%);animation-delay:-2s}.b4{right:20%;top:40px;width:58px;height:70px;background:radial-gradient(circle at 32% 28%,#fff,#fb7185 65%);animation-delay:-3s}.b5{right:5%;top:10px;width:80px;height:96px;background:radial-gradient(circle at 32% 28%,#ffd6e8,#ff2e88 65%);animation-delay:-1.5s}@keyframes float{from{transform:translateY(0) rotate(-2deg)}to{transform:translateY(-14px) rotate(2deg)}}.metric:nth-child(2){transform:translateY(10px)}.row{border-left-color:#ff2e88;border-radius:999px}
@media(max-width:640px){.wrap{padding:14px}.card{padding:16px}}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1188</strong><span style="padding:8px 4px" data-i18n="local"></span></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<div class="balloons" aria-hidden="true"><span class="b b1"></span><span class="b b2"></span><span class="b b3"></span><span class="b b4"></span><span class="b b5"></span></div>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<section class="card"><h2 data-i18n="overview"></h2><div class="metrics" id="metrics"></div>
<h3 data-i18n="details"></h3><div id="rows"></div></section>
<section class="card"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input" aria-label="JSON"></textarea><br>
<button class="btn" id="run" data-i18n="run"></button><button class="btn ghost" id="demo" data-i18n="demo"></button>
<p id="msg" class="note" role="status"></p></section>
<p class="note" data-i18n="limits"></p></div>
<script>
const I18N={
 "en": {
  "local": "local · private",
  "title": "Loneliness Support",
  "subtitle": "Balloons of support for a lonely moment: a gentle check-in, immediate small steps, a ready-to-send message and who to reconnect with first.",
  "overview": "Support for right now",
  "details": "Steps and reconnect ranking",
  "try": "Do your check-in",
  "tryhint": "Paste JSON like the example (intensity/energy 0–10, preference, trusted_person, safe_now, people). Nothing leaves this machine.",
  "run": "Get support",
  "demo": "Load demo",
  "ok": "Support updated.",
  "err": "Invalid JSON or values.",
  "level": "moment level",
  "top": "reconnect first",
  "breath": "breathing rounds",
  "msg": "ready message",
  "days": "days since contact",
  "score": "closeness score",
  "level_steady": "steady",
  "level_tender": "tender",
  "level_heavy": "heavy",
  "level_urgent": "urgent — seek help now",
  "template": "Hi {name}, I've been feeling a bit lonely lately and thought of you. No need for anything big — could we talk a little this week?",
  "limits": "Honest limits: gentle self-support, not therapy, diagnosis or a crisis service. If you might harm yourself or feel unsafe, contact local emergency services, a crisis line in your country, or a trusted person immediately. Persistent loneliness deserves a health professional's care.",
  "step_breathe": "Breathe slowly: in 4, hold 4, out 6 — six rounds.",
  "step_water": "Drink water and step into daylight for two minutes.",
  "step_message_now": "Send one short, honest message to your top person below.",
  "step_walk": "Take a gentle 10-minute walk where people are around.",
  "step_routine": "Anchor the evening: meal, shower, one small pleasant ritual.",
  "step_professional": "Consider a health professional or support group this week.",
  "step_trusted": "Tell a trusted person how today feels, in plain words.",
  "step_urgent": "You marked not feeling safe: contact local emergency services, a crisis line, or a trusted person right now — do not stay alone with this."
 },
 "pt": {
  "local": "local · privado",
  "title": "Apoio de Solidão",
  "subtitle": "Balões de apoio para um momento solitário: check-in gentil, passos pequenos imediatos, mensagem pronta para enviar e com quem reconectar primeiro.",
  "overview": "Apoio para agora",
  "details": "Passos e ranking de reconexão",
  "try": "Faça seu check-in",
  "tryhint": "Cole JSON como o exemplo (intensity/energy 0–10, preference, trusted_person, safe_now, people). Nada sai desta máquina.",
  "run": "Receber apoio",
  "demo": "Carregar demo",
  "ok": "Apoio atualizado.",
  "err": "JSON ou valores inválidos.",
  "level": "nível do momento",
  "top": "reconectar primeiro",
  "breath": "rodadas de respiração",
  "msg": "mensagem pronta",
  "days": "dias desde o contato",
  "score": "pontuação de proximidade",
  "level_steady": "estável",
  "level_tender": "sensível",
  "level_heavy": "pesado",
  "level_urgent": "urgente — busque ajuda agora",
  "template": "Oi, {name}, tenho me sentido um pouco só ultimamente e pensei em você. Nada grandioso — podemos conversar um pouco esta semana?",
  "limits": "Limites honestos: autoapoio gentil, não é terapia, diagnóstico nem serviço de crise. Se você pode se machucar ou se sente inseguro(a), procure imediatamente emergência local, uma linha de crise do seu país ou uma pessoa de confiança. Solidão persistente merece cuidado de um profissional de saúde.",
  "step_breathe": "Respire devagar: inspire 4, segure 4, solte 6 — seis rodadas.",
  "step_water": "Beba água e pegue luz do dia por dois minutos.",
  "step_message_now": "Envie uma mensagem curta e honesta à primeira pessoa abaixo.",
  "step_walk": "Faça uma caminhada leve de 10 minutos onde haja pessoas por perto.",
  "step_routine": "Ancore a noite: refeição, banho, um pequeno ritual agradável.",
  "step_professional": "Considere um profissional de saúde ou grupo de apoio esta semana.",
  "step_trusted": "Conte a uma pessoa de confiança como está hoje, em palavras simples.",
  "step_urgent": "Você marcou não se sentir seguro(a): procure agora emergência local, uma linha de crise ou uma pessoa de confiança — não fique só com isso."
 },
 "es": {
  "local": "local · privado",
  "title": "Apoyo en la Soledad",
  "subtitle": "Globos de apoyo para un momento solitario: registro amable, pasos pequeños inmediatos, un mensaje listo para enviar y con quién reconectar primero.",
  "overview": "Apoyo para ahora",
  "details": "Pasos y ranking de reconexión",
  "try": "Haz tu registro",
  "tryhint": "Pega JSON como el ejemplo (intensity/energy 0–10, preference, trusted_person, safe_now, people). Nada sale de esta máquina.",
  "run": "Recibir apoyo",
  "demo": "Cargar demo",
  "ok": "Apoyo actualizado.",
  "err": "JSON o valores no válidos.",
  "level": "nivel del momento",
  "top": "reconectar primero",
  "breath": "rondas de respiración",
  "msg": "mensaje listo",
  "days": "días desde el contacto",
  "score": "puntuación de cercanía",
  "level_steady": "estable",
  "level_tender": "sensible",
  "level_heavy": "pesado",
  "level_urgent": "urgente: busca ayuda ahora",
  "template": "Hola, {name}, últimamente me he sentido un poco solo/a y pensé en ti. Nada grande: ¿podemos hablar un poco esta semana?",
  "limits": "Límites honestos: autoapoyo amable, no es terapia, diagnóstico ni servicio de crisis. Si podrías hacerte daño o te sientes inseguro/a, contacta de inmediato con emergencias locales, una línea de crisis de tu país o una persona de confianza. La soledad persistente merece atención de un profesional de salud.",
  "step_breathe": "Respira despacio: inhala 4, sostén 4, exhala 6, seis rondas.",
  "step_water": "Bebe agua y toma luz del día durante dos minutos.",
  "step_message_now": "Envía un mensaje corto y honesto a la primera persona de abajo.",
  "step_walk": "Da un paseo suave de 10 minutos donde haya gente cerca.",
  "step_routine": "Ancla la noche: comida, ducha, un pequeño ritual agradable.",
  "step_professional": "Considera un profesional de salud o grupo de apoyo esta semana.",
  "step_trusted": "Cuéntale a una persona de confianza cómo te sientes hoy, con palabras simples.",
  "step_urgent": "Marcaste no sentirte seguro/a: contacta ahora con emergencias locales, una línea de crisis o una persona de confianza; no te quedes solo/a con esto."
 }
};
let lang=localStorage.getItem("ara1188-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
function esc(s){return String(s).replace(/&/g,"&amp;").replace(/</g,"&lt;").replace(/>/g,"&gt;");}
function extra(d,t){const rows=d.steps.map(s=>["●",t["step_"+s]]);
 d.reconnect.forEach(p=>rows.push([p.name+" · "+p.channel,p.last_contact_days+" "+t.days+" · "+t.score+" "+p.score.toFixed(0)]));
 if(d.reconnect.length)rows.push([t.msg,t.template.replace("{name}",d.reconnect[0].name)]);
 return{metrics:[[t.level,t["level_"+d.level]],[t.top,d.reconnect.length?d.reconnect[0].name:"—"],[t.breath,String(d.breathing.cycles)]],rows:rows}}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]||e.dataset.i18n);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function render(){const t=I18N[lang];const x=extra(data,t);
 document.getElementById("metrics").innerHTML=x.metrics.map(m=>'<div class="metric"><b>'+esc(m[1])+'</b><span>'+esc(m[0])+'</span></div>').join("");
 document.getElementById("rows").innerHTML=x.rows.map(r=>'<div class="row"><span>'+esc(r[0])+'</span><strong>'+esc(r[1])+'</strong></div>').join("");}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1188-lang",lang);apply();});
async function loadDemo(){const r=await fetch("/api/demo");data=await r.json();render();}
document.getElementById("demo").onclick=async()=>{await loadDemo();document.getElementById("msg").textContent=I18N[lang].ok;};
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/support",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0;data=await r.json();render();document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
document.getElementById("input").value="{\"intensity\": 6, \"energy\": 4, \"preference\": \"message\", \"trusted_person\": true, \"safe_now\": true, \"people\": [{\"name\": \"Marina\", \"closeness\": 5, \"last_contact_days\": 21, \"channel\": \"message\"}, {\"name\": \"Rafael\", \"closeness\": 4, \"last_contact_days\": 9, \"channel\": \"call\"}, {\"name\": \"Lúcia\", \"closeness\": 3, \"last_contact_days\": 34, \"channel\": \"visit\"}, {\"name\": \"Tomás\", \"closeness\": 2, \"last_contact_days\": 3, \"channel\": \"message\"}]}";
loadDemo().then(apply);apply();
</script></body></html>
`
