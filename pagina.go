package main

// Página web do ARA 255 — vinho/rosé, caixa de presente herói que abre
// ao clique revelando a ideia vencedora, divisão de custos em barras.
const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 255 · Presentes em Grupo</title>
<style>
:root{--bg:#2a0a14;--vidro:rgba(76,5,25,.5);--borda:rgba(253,164,175,.28);
--texto:#fff1f2;--muted:#fda4af;--rose:#fb7185;--vinho:#be123c}
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;color:var(--texto);
background:radial-gradient(860px 480px at 88% -10%,#881337 0,transparent 60%),
radial-gradient(640px 420px at -10% 110%,#4c0519 0,transparent 55%),var(--bg);min-height:100vh}
main{max-width:1120px;margin:0 auto;padding:28px 20px 48px}
h1{margin:0;font-size:34px;letter-spacing:-.5px}h1 span{color:var(--rose)}
.sub{color:var(--muted);margin:6px 0 0}
.grade{display:grid;grid-template-columns:380px 1fr;gap:16px;margin-top:24px;align-items:start}
@media(max-width:840px){.grade{grid-template-columns:1fr}}
.cartao{background:var(--vidro);border:1px solid var(--borda);border-radius:22px;padding:20px;
backdrop-filter:blur(10px);box-shadow:0 18px 40px rgba(0,0,0,.45)}
.caixa{position:relative;width:230px;height:210px;margin:14px auto;cursor:pointer}
.corpo{position:absolute;left:15px;bottom:0;width:200px;height:140px;border-radius:12px;
background:linear-gradient(160deg,#be123c,#881337);box-shadow:inset 0 -18px 30px rgba(0,0,0,.35)}
.tampa{position:absolute;left:0;bottom:132px;width:230px;height:44px;border-radius:12px;
background:linear-gradient(160deg,#e11d48,#9f1239);transform-origin:12% 100%;
transition:transform .6s cubic-bezier(.2,1.4,.4,1);z-index:2}
.fita{position:absolute;left:104px;bottom:0;width:22px;height:176px;background:#fda4af;z-index:1}
.laco{position:absolute;left:73px;bottom:168px;width:84px;height:42px;z-index:3;transition:transform .6s}
.laco:before,.laco:after{content:"";position:absolute;width:40px;height:40px;border:9px solid var(--rose);
border-radius:50% 50% 50% 8px}
.laco:before{left:0;transform:rotate(-24deg)}.laco:after{right:0;transform:scaleX(-1) rotate(-24deg)}
.caixa.aberta .tampa{transform:rotate(-38deg) translate(-26px,-34px)}
.caixa.aberta .laco{transform:translate(-52px,-58px) rotate(-30deg);opacity:.85}
.revelado{text-align:center;min-height:64px}
.revelado b{font-size:22px;color:#fecdd3}
.numeros{display:grid;grid-template-columns:repeat(3,1fr);gap:12px;margin-top:14px}
.numero{background:rgba(42,10,20,.55);border:1px solid var(--borda);border-radius:16px;padding:14px}
.numero b{font-size:26px;display:block}.numero small{color:var(--muted)}
.pessoa{margin-top:14px}.pessoa .topo{display:flex;justify-content:space-between;font-size:14px}
.barra{height:14px;border-radius:999px;background:#4c0519;overflow:hidden;margin-top:6px}
.barra i{display:block;height:100%;background:linear-gradient(90deg,var(--vinho),var(--rose));
border-radius:999px}
.pilula{display:inline-block;padding:3px 10px;border-radius:999px;font-size:11px;font-weight:700;
background:rgba(251,113,133,.16);color:#fecdd3;margin-left:6px}
.ideia{display:flex;justify-content:space-between;align-items:center;gap:10px;padding:12px 14px;
margin-top:10px;background:rgba(42,10,20,.55);border:1px solid var(--borda);border-radius:14px}
.ideia.vencedora{border-color:var(--rose);background:rgba(190,18,60,.28)}
.voto{background:var(--rose);color:#4c0519;border:0;border-radius:999px;padding:7px 14px;
font-weight:800;cursor:pointer;flex:none}
textarea{width:100%;min-height:100px;border-radius:14px;border:1px solid var(--borda);
background:rgba(42,10,20,.65);color:var(--texto);padding:12px;font-family:ui-monospace,monospace}
.acao{background:var(--rose);color:#4c0519;border:0;border-radius:999px;padding:10px 20px;
font-weight:800;cursor:pointer;margin-top:10px}
.alerta{background:rgba(253,224,71,.1);border:1px solid rgba(253,224,71,.35);border-radius:14px;
padding:10px 14px;margin-top:10px;font-size:14px}
.aviso{color:var(--muted);font-size:13px;margin-top:18px}
</style></head><body><main>
<h1>ARA 255 · Presentes <span>em Grupo</span></h1>
<p class="sub" id="subtitulo">Organizar surpresas e dividir custos, sem climão.</p>
<section class="grade">
 <article class="cartao">
  <div class="caixa" id="caixa" title="Clique para abrir a surpresa">
   <div class="corpo"></div><div class="fita"></div><div class="tampa"></div><div class="laco"></div>
  </div>
  <div class="revelado" id="revelado"><small class="sub">clique na caixa para revelar a ideia vencedora</small></div>
  <div class="numeros">
   <div class="numero"><b id="arrecadado">–</b><small>arrecadado</small></div>
   <div class="numero"><b id="cota">–</b><small>cota por pessoa</small></div>
   <div class="numero"><b id="falta">–</b><small>falta p/ orçamento</small></div>
  </div>
 </article>
 <div>
  <article class="cartao"><h2 style="margin-top:0">Divisão de custos</h2><div id="divisao"></div>
   <div id="alertas"></div></article>
  <article class="cartao" style="margin-top:16px"><h2 style="margin-top:0">Ideias em votação</h2>
   <div id="ideias"></div></article>
 </div>
</section>
<section class="cartao" style="margin-top:16px"><h2 style="margin-top:0">Planejar outra surpresa</h2>
<p class="sub">Cole o JSON do presente — o planejamento roda só nesta máquina.</p>
<textarea id="entrada" aria-label="JSON do presente"></textarea>
<button class="acao" id="analisar">Planejar localmente</button>
<p class="aviso" id="recado"></p></section>
<p class="aviso">Local e privado em 127.0.0.1:2550 · sem rede externa · segredos mascarados ·
a surpresa não sai desta máquina.</p>
</main><script>
let rel=null;
const reais=c=>(c<0?"-":"")+"R$ "+(Math.abs(c)/100).toFixed(2).replace(".",",");
function render(){
 document.getElementById("subtitulo").textContent=
  rel.ocasiao+" de "+rel.homenageado+" · "+rel.data+(rel.manter_segredo?" · surpresa 🤫":"");
 document.getElementById("arrecadado").textContent=reais(rel.arrecadado_centavos);
 document.getElementById("cota").textContent=reais(rel.cota_centavos);
 document.getElementById("falta").textContent=reais(rel.falta_orcamento_centavos);
 const max=Math.max(rel.cota_centavos,...rel.divisao.map(d=>d.contribuicao_centavos),1);
 document.getElementById("divisao").innerHTML=rel.divisao.map(function(d){
  var extra="";
  if(d.excedente_centavos)extra+='<span class="pilula">+'+reais(d.excedente_centavos)+' acima da cota</span>';
  if(d.falta_para_cota_centavos&&d.confirmado)extra+='<span class="pilula">faltam '+reais(d.falta_para_cota_centavos)+' p/ cota</span>';
  return '<div class="pessoa"><div class="topo"><span><b>'+d.nome+'</b>'+
   '<span class="pilula">'+(d.confirmado?"confirmado":"não confirmou")+"</span>"+extra+
   "</span><b>"+reais(d.contribuicao_centavos)+"</b></div>"+
   '<div class="barra"><i style="width:'+(100*d.contribuicao_centavos/max)+'%"></i></div></div>';
 }).join("");
 document.getElementById("alertas").innerHTML=rel.alertas.map(function(a){
  return '<div class="alerta">'+a+"</div>";}).join("");
 document.getElementById("ideias").innerHTML=rel.ideias.map(function(ideia,i){
  return '<div class="ideia '+(i===0?"vencedora":"")+'"><div><b>'+ideia.titulo+"</b>"+
   '<span class="pilula">'+reais(ideia.preco_centavos)+"</span>"+
   (i===0?'<span class="pilula">vencedora</span>':"")+"</div>"+
   '<button class="voto" data-i="'+i+'">\u2665 '+ideia.votos+"</button></div>";
 }).join("");
 document.querySelectorAll(".voto").forEach(function(b){b.onclick=function(){
   rel.ideias[+b.dataset.i].votos++;
   rel.ideias.sort(function(a,b2){return b2.votos-a.votos||a.preco_centavos-b2.preco_centavos;});
   rel.vencedora=rel.ideias[0];render();revelar(false);};});
}
function revelar(alternar){
 if(alternar===undefined)alternar=true;
 var caixa=document.getElementById("caixa");
 if(alternar)caixa.classList.toggle("aberta");
 if(caixa.classList.contains("aberta")&&rel.vencedora)
  document.getElementById("revelado").innerHTML=
   "<b>"+rel.vencedora.titulo+'</b><br><small class="sub">'+reais(rel.vencedora.preco_centavos)+" \u00b7 "+
   (rel.vencedora_cabe_no_arrecadado?"cabe no arrecadado, sobram "+reais(rel.sobra_apos_ideia_centavos)
    :"ainda não cabe no arrecadado")+"</small>";
 else if(alternar)
  document.getElementById("revelado").innerHTML=
   '<small class="sub">clique na caixa para revelar a ideia vencedora</small>';
}
document.getElementById("caixa").onclick=()=>revelar(true);
fetch("/api/demo").then(r=>r.json()).then(d=>{rel=d;render();});
document.getElementById("analisar").onclick=async()=>{
 const recado=document.getElementById("recado");
 try{const r=await fetch("/api/analisar",{method:"POST",headers:{"Content-Type":"application/json"},
   body:document.getElementById("entrada").value});
  const d=await r.json();if(!r.ok)throw new Error(d.erro||r.status);
  rel=d;render();recado.textContent="Surpresa planejada localmente.";}
 catch(e){recado.textContent="Não deu: "+e.message;}};
</script></body></html>
`
