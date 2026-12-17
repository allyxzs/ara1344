package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1344 — Classic Cinema Atelier</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 500px at 12% -10%,#431407,transparent),radial-gradient(800px 520px at 112% 112%,#3b1d08,transparent),#17110b;color:#fff7ed}
.wrap{max-width:1220px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.07);border:1px solid rgba(253,186,116,.35);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#ffedd5;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#fdba74,#fb923c);color:#431407}
h1{font-size:clamp(30px,5vw,54px);margin:18px 0 4px}.sub{color:#fed7aa;max-width:760px;line-height:1.55}
.card{background:rgba(255,255,255,.06);border:1px solid rgba(253,186,116,.28);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.4);margin-top:18px}
.form{display:grid;grid-template-columns:repeat(auto-fit,minmax(170px,1fr));gap:14px}
label{font-size:13px;text-transform:uppercase;letter-spacing:.07em;color:#fdba74;font-weight:700;display:block}
select,input[type=number]{width:100%;margin-top:7px;padding:12px;border-radius:14px;border:1px solid rgba(253,186,116,.4);background:#241407;color:#fff7ed;font-size:16px}
.checks{display:flex;flex-wrap:wrap;gap:9px;margin-top:16px}
.checks label{display:inline-flex;gap:7px;align-items:center;text-transform:none;letter-spacing:0;font-size:14px;color:#ffedd5;background:rgba(255,255,255,.07);border:1px solid rgba(253,186,116,.3);border-radius:999px;padding:8px 13px;cursor:pointer}
.btn{border:0;border-radius:999px;padding:13px 26px;font-weight:800;background:linear-gradient(90deg,#fdba74,#fb923c);color:#431407;cursor:pointer;margin-top:18px;font-size:16px}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:14px;margin-top:16px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(253,186,116,.25);border-radius:20px;padding:16px}
.kpi b{font-size:34px;display:block;color:#fdba74}.kpi span{color:#fed7aa;font-size:12px;text-transform:uppercase;letter-spacing:.08em}
.board{display:grid;grid-template-columns:repeat(auto-fill,minmax(215px,1fr));gap:16px;margin-top:14px}
.frame{background:#fff7ed;color:#431407;border-radius:14px;padding:10px;box-shadow:0 14px 34px rgba(0,0,0,.45);transform:rotate(-.4deg)}
.frame:nth-child(even){transform:rotate(.5deg)}
.sketch{position:relative;aspect-ratio:4/3;border:3px solid #431407;border-radius:6px;overflow:hidden;background:linear-gradient(180deg,#ffedd5,#fdba74)}
.sketch:before{content:"";position:absolute;inset:auto -10% 18% -10%;height:46%;background:repeating-linear-gradient(115deg,rgba(67,20,7,.55) 0 3px,transparent 3px 14px);transform:skewY(-4deg)}
.sketch:after{content:"";position:absolute;width:34%;height:34%;border:4px solid #431407;border-radius:50%;left:33%;top:16%;background:rgba(255,247,237,.75)}
.frame.s1 .sketch{background:linear-gradient(200deg,#431407,#9a3412 70%,#fdba74)}
.frame.s2 .sketch{background:repeating-linear-gradient(90deg,#ffedd5 0 26px,#fed7aa 26px 52px)}
.frame.s3 .sketch{background:radial-gradient(circle at 72% 24%,#fff7ed 0 12%,#fb923c 13% 34%,#431407 72%)}
.num{position:absolute;z-index:2;left:8px;top:8px;background:#431407;color:#fdba74;font-weight:800;border-radius:999px;padding:3px 11px}
.frame h3{margin:10px 2px 3px;font-size:15px;letter-spacing:.05em}
.frame p{margin:3px 2px;font-size:13.5px;line-height:1.45}
.frame .meta{font-family:monospace;font-size:12px;color:#9a3412}
.titles{display:flex;flex-wrap:wrap;gap:10px}.titles span{background:rgba(253,186,116,.16);border:1px solid rgba(253,186,116,.45);border-radius:999px;padding:9px 15px;font-weight:700}
.row{display:flex;flex-wrap:wrap;gap:8px 16px;justify-content:space-between;padding:12px 15px;border-radius:15px;background:rgba(255,255,255,.06);margin-top:9px;border-left:6px solid #fb923c}
.bar{height:14px;border-radius:999px;background:rgba(255,255,255,.12);overflow:hidden;margin-top:6px}.bar i{display:block;height:100%;background:linear-gradient(90deg,#fdba74,#f97316)}
.note{color:#fed7aa;font-size:14px;line-height:1.55;margin-top:16px}
h2{margin:4px 0 10px}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1344</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>

<section class="card"><h2 data-i18n="brief"></h2>
<div class="form">
<div><label data-i18n="genre"></label><select id="genre">
<option value="noir" data-i18n="g_noir"></option><option value="western" data-i18n="g_western"></option>
<option value="musical" data-i18n="g_musical"></option><option value="melodrama" data-i18n="g_melodrama"></option>
<option value="horror" data-i18n="g_horror"></option><option value="adventure" data-i18n="g_adventure"></option></select></div>
<div><label data-i18n="era"></label><select id="era">
<option value="silent" data-i18n="e_silent"></option><option value="golden" data-i18n="e_golden"></option>
<option value="technicolor" data-i18n="e_technicolor"></option><option value="new_wave" data-i18n="e_new_wave"></option></select></div>
<div><label data-i18n="budget"></label><input type="number" id="budget" value="18000" min="1"></div>
<div><label data-i18n="days"></label><input type="number" id="days" value="6" min="1" max="60"></div>
</div>
<label style="margin-top:16px" data-i18n="restrictions"></label>
<div class="checks" id="restrictions"></div>
<button class="btn" id="run" data-i18n="create"></button>
<p id="msg" class="note"></p></section>

<section class="card"><h2 data-i18n="titles"></h2><p id="logline" class="note" style="margin-top:0"></p>
<div class="titles" id="titles"></div>
<div class="kpis">
<div class="kpi"><span data-i18n="shots"></span><b id="k-shots">–</b></div>
<div class="kpi"><span data-i18n="runtime"></span><b id="k-runtime">–</b></div>
<div class="kpi"><span data-i18n="feasibility"></span><b id="k-feas">–</b></div>
<div class="kpi"><span data-i18n="verdict"></span><b id="k-verdict" style="font-size:24px">–</b></div>
</div></section>

<section class="card"><h2 data-i18n="storyboard"></h2><p class="note" data-i18n="boardhint"></p>
<div class="board" id="board"></div></section>

<section class="card"><h2 data-i18n="schedule"></h2><div id="schedule"></div></section>
<section class="card"><h2 data-i18n="budgetlines"></h2><div id="budgetlines"></div></section>
<section class="card"><h2 data-i18n="props"></h2><div id="props"></div></section>
<section class="card"><h2 data-i18n="risks"></h2><div id="risks"></div></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const RESTRICTIONS=["one_room","single_night","small_cast","black_white","practical_effects","no_dialogue","natural_light","handheld"];
const I18N={
en:{title:"Classic Cinema Atelier",subtitle:"A local atelier for classic-cinema-inspired projects: pick genre, era, restrictions, budget and days — get title ideas, a storyboard, schedule, props and risks. Private and offline.",brief:"Your brief",genre:"Genre",era:"Era",budget:"Budget",days:"Shooting days",restrictions:"Creative restrictions",create:"Create project",titles:"Title ideas",shots:"Storyboard shots",runtime:"Est. runtime (min)",feasibility:"Feasibility /100",verdict:"Verdict",storyboard:"Storyboard",boardhint:"Each frame: shot type, lens, movement, duration and shooting day — deterministic for the same brief.",schedule:"Shooting schedule",budgetlines:"Budget breakdown",props:"Props & costume",risks:"Risks & mitigations",limits:"Honest limits: a local planning sketch inspired by classic cinema, not a production guarantee. Original scripts/characters only — inspiration is not a license to copy protected films, music or likenesses; check rights before any public use.",ok:"Project created locally.",err:"Invalid brief — check genre, era, budget and days.",day:"Day",call:"call",g_noir:"Noir",g_western:"Western",g_musical:"Musical",g_melodrama:"Melodrama",g_horror:"Horror",g_adventure:"Adventure",e_silent:"Silent era (1920s)",e_golden:"Golden age (1930s–40s)",e_technicolor:"Technicolor (1950s)",e_new_wave:"New wave (1960s)",r_one_room:"One room",r_single_night:"Single night",r_small_cast:"Small cast",r_black_white:"Black & white",r_practical_effects:"Practical effects",r_no_dialogue:"No dialogue",r_natural_light:"Natural light",r_handheld:"Handheld",c_cast:"Cast",c_crew:"Crew",c_locations:"Locations",c_props_costume:"Props & costume",c_stock_post:"Stock & post",c_contingency:"Contingency",v_ready:"Ready to shoot",v_tight:"Tight — trim scope",v_rethink:"Rethink scope",low:"low",medium:"medium",high:"high"},
pt:{title:"Ateliê de Cinema Clássico",subtitle:"Um ateliê local para projetos inspirados em cinema clássico: escolha gênero, era, restrições, orçamento e dias — receba ideias de título, storyboard, cronograma, adereços e riscos. Privado e offline.",brief:"Seu briefing",genre:"Gênero",era:"Era",budget:"Orçamento",days:"Dias de filmagem",restrictions:"Restrições criativas",create:"Criar projeto",titles:"Ideias de título",shots:"Planos do storyboard",runtime:"Duração est. (min)",feasibility:"Viabilidade /100",verdict:"Veredito",storyboard:"Storyboard",boardhint:"Cada quadro: tipo de plano, lente, movimento, duração e dia de filmagem — determinístico para o mesmo briefing.",schedule:"Cronograma de filmagem",budgetlines:"Divisão do orçamento",props:"Adereços e figurino",risks:"Riscos e mitigações",limits:"Limites honestos: um esboço local de planejamento inspirado em cinema clássico, não uma garantia de produção. Só roteiros/personagens originais — inspiração não é licença para copiar filmes, músicas ou imagens protegidas; confira direitos antes de qualquer uso público.",ok:"Projeto criado localmente.",err:"Briefing inválido — confira gênero, era, orçamento e dias.",day:"Dia",call:"chamada",g_noir:"Noir",g_western:"Faroeste",g_musical:"Musical",g_melodrama:"Melodrama",g_horror:"Terror",g_adventure:"Aventura",e_silent:"Cinema mudo (anos 1920)",e_golden:"Era de ouro (1930–40)",e_technicolor:"Technicolor (anos 1950)",e_new_wave:"Nouvelle vague (anos 1960)",r_one_room:"Um só ambiente",r_single_night:"Uma só noite",r_small_cast:"Elenco pequeno",r_black_white:"Preto e branco",r_practical_effects:"Efeitos práticos",r_no_dialogue:"Sem diálogo",r_natural_light:"Luz natural",r_handheld:"Câmera na mão",c_cast:"Elenco",c_crew:"Equipe",c_locations:"Locações",c_props_costume:"Adereços e figurino",c_stock_post:"Película e pós",c_contingency:"Reserva",v_ready:"Pronto para filmar",v_tight:"Apertado — corte escopo",v_rethink:"Repensar escopo",low:"baixo",medium:"médio",high:"alto"},
es:{title:"Taller de Cine Clásico",subtitle:"Un taller local para proyectos inspirados en el cine clásico: elige género, era, restricciones, presupuesto y días — recibe ideas de título, storyboard, cronograma, atrezzo y riesgos. Privado y sin conexión.",brief:"Tu brief",genre:"Género",era:"Era",budget:"Presupuesto",days:"Días de rodaje",restrictions:"Restricciones creativas",create:"Crear proyecto",titles:"Ideas de título",shots:"Planos del storyboard",runtime:"Duración est. (min)",feasibility:"Viabilidad /100",verdict:"Veredicto",storyboard:"Storyboard",boardhint:"Cada cuadro: tipo de plano, lente, movimiento, duración y día de rodaje — determinista para el mismo brief.",schedule:"Cronograma de rodaje",budgetlines:"División del presupuesto",props:"Atrezzo y vestuario",risks:"Riesgos y mitigaciones",limits:"Límites honestos: un boceto local de planificación inspirado en el cine clásico, no una garantía de producción. Solo guiones/personajes originales: la inspiración no es licencia para copiar películas, música o imágenes protegidas; revisa los derechos antes de cualquier uso público.",ok:"Proyecto creado localmente.",err:"Brief no válido: revisa género, era, presupuesto y días.",day:"Día",call:"llamada",g_noir:"Noir",g_western:"Wéstern",g_musical:"Musical",g_melodrama:"Melodrama",g_horror:"Terror",g_adventure:"Aventura",e_silent:"Cine mudo (años 1920)",e_golden:"Edad de oro (1930–40)",e_technicolor:"Technicolor (años 1950)",e_new_wave:"Nueva ola (años 1960)",r_one_room:"Una sola sala",r_single_night:"Una sola noche",r_small_cast:"Elenco pequeño",r_black_white:"Blanco y negro",r_practical_effects:"Efectos prácticos",r_no_dialogue:"Sin diálogo",r_natural_light:"Luz natural",r_handheld:"Cámara en mano",c_cast:"Elenco",c_crew:"Equipo",c_locations:"Locaciones",c_props_costume:"Atrezzo y vestuario",c_stock_post:"Película y pos",c_contingency:"Reserva",v_ready:"Listo para rodar",v_tight:"Ajustado: recorta alcance",v_rethink:"Repensar alcance",low:"bajo",medium:"medio",high:"alto"}};
let lang=localStorage.getItem("ara1344-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
const esc=s=>String(s).replace(/[&<>"]/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;"}[c]));
function buildChecks(){const checked=new Set([...document.querySelectorAll("#restrictions input:checked")].map(i=>i.value));
 if(!document.querySelector("#restrictions input")){["one_room","black_white","small_cast"].forEach(r=>checked.add(r));}
 document.getElementById("restrictions").innerHTML=RESTRICTIONS.map(r=>'<label><input type="checkbox" value="'+r+'"'+(checked.has(r)?" checked":"")+'>'+esc(I18N[lang]["r_"+r])+"</label>").join("");}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 buildChecks(); if(data)render();}
function render(){const d=data,t=I18N[lang];
 document.getElementById("logline").textContent=d.logline;
 document.getElementById("titles").innerHTML=d.titles.map(x=>"<span>"+esc(x)+"</span>").join("");
 document.getElementById("k-shots").textContent=d.total_shots;
 document.getElementById("k-runtime").textContent=d.runtime_min;
 document.getElementById("k-feas").textContent=d.feasibility;
 document.getElementById("k-verdict").textContent=t["v_"+d.verdict];
 document.getElementById("board").innerHTML=d.storyboard.map((s,i)=>'<article class="frame s'+(i%4)+'"><div class="sketch"><span class="num">#'+s.n+'</span></div><h3>'+esc(s.shot_type)+'</h3><p>'+esc(s.description)+'</p><p class="meta">'+esc(s.lens)+' · '+esc(s.movement)+' · '+s.duration_sec+'s · '+t.day+' '+s.day+"</p></article>").join("");
 document.getElementById("schedule").innerHTML=d.schedule.map(x=>'<div class="row"><strong>'+t.day+" "+x.day+" · "+t.call+" "+esc(x.call)+'</strong><span>#'+esc(x.scenes)+" · "+esc(x.location)+" — "+esc(x.focus)+"</span></div>").join("");
 const max=Math.max(...d.budget_lines.map(l=>l.pct));
 document.getElementById("budgetlines").innerHTML=d.budget_lines.map(l=>'<div style="margin-top:12px"><div class="row" style="margin:0"><strong>'+esc(t["c_"+l.category])+'</strong><span>'+l.amount.toFixed(2)+" · "+l.pct+"%</span></div><div class=\"bar\"><i style=\"width:"+(l.pct/max*100)+"%\"></i></div></div>").join("");
 document.getElementById("props").innerHTML=d.props.map(p=>'<div class="row"><strong>'+esc(p.name)+'</strong><span>'+esc(p.source)+" · "+p.est_cost.toFixed(2)+"</span></div>").join("");
 document.getElementById("risks").innerHTML=d.risks.map(r=>'<div class="row"><strong>['+esc(t[r.level])+"] "+esc(r.name)+'</strong><span>'+esc(r.mitigation)+"</span></div>").join("");}
async function load(url,opts){const r=await fetch(url,opts); if(!r.ok)throw 0; data=await r.json(); render();}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=async()=>{lang=b.dataset.lang;localStorage.setItem("ara1344-lang",lang);apply();
 try{await load("/api/demo?lang="+lang);}catch(e){}});
document.getElementById("run").onclick=async()=>{const brief={genre:document.getElementById("genre").value,era:document.getElementById("era").value,
 budget:parseFloat(document.getElementById("budget").value),days:parseInt(document.getElementById("days").value,10),lang:lang,
 restrictions:[...document.querySelectorAll("#restrictions input:checked")].map(i=>i.value)};
 try{await load("/api/project",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(brief)});
  document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
apply();
load("/api/demo?lang="+lang).catch(()=>{});
</script></body></html>`
