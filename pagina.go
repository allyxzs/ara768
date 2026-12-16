package main

import "strings"

// PaginaHTML é a mina de carvão: galeria escorada por toras, a gaiola do
// canário pendurada no centro, lampião, vagonete de carvão e o caderno do
// mineiro com o JSON da rampa. HTML/CSS/JS inline, sem CDN, 100% offline.
func PaginaHTML() string {
	return strings.Replace(pagina, "__CANARIO_DEMO__", string(canarioDemoJSON), 1)
}

const pagina = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 768 · Deploy Canário — a gaiola na mina</title>
<style>
  * { box-sizing: border-box; }
  body { margin:0; font-family: Georgia,'Times New Roman',serif; color:#f2e3c2; background:#17100a; }
  /* ---------- a galeria da mina ---------- */
  .mina { position:relative; height:540px; overflow:hidden;
          background:radial-gradient(ellipse 720px 430px at 50% 42%, #4a3826 0%, #2e2115 52%, #17100a 100%); }
  .arco { position:absolute; left:50%; top:26px; transform:translateX(-50%);
          width:min(880px,94vw); height:470px; border:26px solid #5a4632; border-bottom:none;
          border-radius:440px 440px 0 0; box-shadow:inset 0 0 0 6px #3a2a1a, inset 0 0 90px rgba(0,0,0,.8); }
  .arco::before { content:""; position:absolute; inset:38px 38px 0; border:18px solid #4a3826;
                  border-bottom:none; border-radius:380px 380px 0 0; opacity:.75; }
  .tora { position:absolute; top:0; width:34px; height:100%;
          background:repeating-linear-gradient(#6b5236 0 46px,#5a4632 46px 50px);
          border-left:3px solid #3a2a1a; border-right:3px solid #3a2a1a; }
  .tora.esq { left:6%; } .tora.dir { right:6%; }
  .viga { position:absolute; left:6%; right:6%; top:52px; height:30px;
          background:repeating-linear-gradient(90deg,#6b5236 0 58px,#5a4632 58px 62px);
          border-top:3px solid #3a2a1a; border-bottom:3px solid #3a2a1a; }
  .chao { position:absolute; left:0; right:0; bottom:0; height:74px;
          background:linear-gradient(#2e2115,#17100a); border-top:4px solid #3a2a1a; }
  .trilho { position:absolute; left:0; right:0; bottom:26px; height:6px; background:#8a8a8a;
            box-shadow:0 14px 0 #6e6e6e; }
  .dormentes { position:absolute; left:0; right:0; bottom:12px; height:34px;
               background:repeating-linear-gradient(90deg,transparent 0 54px,#4a3826 54px 74px); }
  /* lampião */
  .lampiao { position:absolute; left:13%; top:96px; text-align:center; }
  .lampiao .gancho { width:4px; height:44px; margin:0 auto; background:#8a8a8a; }
  .lampiao .vidro { width:52px; height:66px; margin:0 auto; border:4px solid #2b2b2b;
                    border-radius:10px 10px 14px 14px;
                    background:radial-gradient(circle at 50% 58%, #ffe9a8 0 26%, #f2b63c 55%, #b3761a 100%);
                    box-shadow:0 0 66px 30px rgba(242,182,60,.34); }
  .lampiao .base { width:64px; height:14px; margin:-2px auto 0; background:#2b2b2b; border-radius:4px; }
  /* placa de madeira */
  .placa { position:absolute; right:9%; top:110px; width:196px; padding:14px 16px; transform:rotate(2deg);
           background:repeating-linear-gradient(#7a6238 0 30px,#6b5236 30px 33px);
           border:4px solid #3a2a1a; color:#fdf3d8; font-size:14px; line-height:1.5;
           box-shadow:0 10px 20px rgba(0,0,0,.5); }
  .placa b { letter-spacing:.14em; }
  /* ---------- a gaiola e o canário ---------- */
  .corrente { position:absolute; left:50%; top:82px; width:6px; height:74px; transform:translateX(-50%);
              background:repeating-linear-gradient(#9a9a9a 0 8px,#5e5e5e 8px 12px); }
  .gaiola { position:absolute; left:50%; top:156px; transform:translateX(-50%); width:250px; height:292px;
            animation:balanco 5s ease-in-out infinite; transform-origin:50% -70px; }
  @keyframes balanco { 0%,100%{transform:translateX(-50%) rotate(1.6deg)} 50%{transform:translateX(-50%) rotate(-1.6deg)} }
  .gaiola .cupula { height:74px; border:5px solid #c9a227; border-bottom:none;
                    border-radius:125px 125px 0 0;
                    background:repeating-linear-gradient(90deg,transparent 0 22px,rgba(201,162,39,.85) 22px 26px); }
  .gaiola .corpo { height:196px; border:5px solid #c9a227; border-top:none;
                   background:repeating-linear-gradient(90deg,transparent 0 22px,rgba(201,162,39,.85) 22px 26px),
                              radial-gradient(ellipse at 50% 40%, rgba(255,233,168,.20), transparent 70%); }
  .gaiola .bandeja { height:24px; background:#8a6d1a; border:4px solid #5e4a10; border-radius:4px;
                     text-align:center; color:#fdf3d8; font-size:12px; letter-spacing:.22em; line-height:18px; }
  .poleiro { position:absolute; left:18px; right:18px; top:196px; height:9px; border-radius:5px;
             background:#6b5236; border:2px solid #3a2a1a; }
  .canario { position:absolute; left:50%; top:104px; transform:translateX(-50%); width:118px; height:104px;
             transition:transform .6s ease; }
  .canario .corpinho { position:absolute; left:14px; top:22px; width:88px; height:66px;
                       background:radial-gradient(circle at 38% 30%, #ffe066, #f2c41c 68%, #d9a40a);
                       border:3px solid #a97c06; border-radius:52% 48% 46% 54% / 58% 62% 38% 42%; }
  .canario .asa { position:absolute; left:34px; top:40px; width:52px; height:34px;
                  background:#e0a81f; border:3px solid #a97c06; border-radius:60% 20% 60% 30%;
                  transform-origin:12px 8px; }
  .canario .cabeca { position:absolute; right:2px; top:0; width:46px; height:46px; border-radius:50%;
                     background:radial-gradient(circle at 38% 30%, #ffe066, #f2c41c 70%, #d9a40a);
                     border:3px solid #a97c06; }
  .canario .olho { position:absolute; right:14px; top:14px; width:8px; height:8px; border-radius:50%;
                   background:#241a12; }
  .canario .bico { position:absolute; right:-14px; top:20px; width:0; height:0;
                   border-top:7px solid transparent; border-bottom:7px solid transparent;
                   border-left:18px solid #e07b1f; }
  .canario .rabo { position:absolute; left:-16px; top:52px; width:44px; height:16px;
                   background:#e0a81f; border:3px solid #a97c06; border-radius:4px;
                   transform:rotate(28deg); }
  .canario .pes { position:absolute; left:52px; top:88px; width:4px; height:16px; background:#b3761a;
                  box-shadow:16px 0 0 #b3761a; }
  .fala { position:absolute; left:50%; top:64px; transform:translateX(70px); background:#fdfaf2;
          color:#241a12; border:3px solid #241a12; border-radius:16px; padding:7px 14px;
          font-size:17px; font-weight:bold; white-space:nowrap; }
  .fala::after { content:""; position:absolute; left:-12px; bottom:8px; width:14px; height:14px;
                 background:#fdfaf2; border-left:3px solid #241a12; border-bottom:3px solid #241a12;
                 transform:rotate(45deg); }
  /* estados do canário conforme a decisão */
  .mina.promover .canario .asa { animation:bater .5s ease-in-out 6; }
  @keyframes bater { 0%,100%{transform:rotate(0)} 50%{transform:rotate(-38deg)} }
  .mina.pausar .canario { animation:tossir .45s ease-in-out 6; }
  @keyframes tossir { 0%,100%{transform:translateX(-50%) rotate(0)} 40%{transform:translateX(-46%) rotate(7deg)} }
  .mina.abortar .canario { transform:translateX(-50%) rotate(158deg) translateY(-16px); }
  .mina.aguardar .canario { transform:translateX(-50%) rotate(-8deg); }
  /* vagonete de carvão */
  .vagonete { position:absolute; right:10%; bottom:44px; width:190px; }
  .vagonete .carvao { height:44px; margin:0 12px -8px;
                      background:radial-gradient(circle at 22% 70%, #3d3d3d 0 18px, transparent 19px),
                                 radial-gradient(circle at 52% 40%, #2b2b2b 0 24px, transparent 25px),
                                 radial-gradient(circle at 80% 66%, #444 0 17px, transparent 18px); }
  .vagonete .caixa { height:74px; background:repeating-linear-gradient(#5a4632 0 22px,#4a3826 22px 26px);
                     border:4px solid #2e2115; clip-path:polygon(0 0,100% 0,90% 100%,10% 100%); }
  .vagonete .rodas { display:flex; justify-content:space-between; padding:0 26px; margin-top:-6px; }
  .vagonete .rodas i { width:34px; height:34px; border-radius:50%; background:#2b2b2b;
                       border:5px solid #6e6e6e; display:block; }
  .picareta { position:absolute; left:9%; bottom:52px; font-size:15px; color:#c9b18a;
              letter-spacing:.2em; transform:rotate(-6deg); }
  /* ---------- caderno do mineiro ---------- */
  .painel { max-width:980px; margin:-30px auto 44px; position:relative; z-index:3; padding:0 18px; }
  .caderno { background:#fdf6e0; color:#33241a; border:3px solid #8a6d1a; border-radius:6px;
             padding:22px 26px; box-shadow:0 12px 26px rgba(0,0,0,.55);
             background-image:repeating-linear-gradient(#fdf6e0 0 27px,#eadfc0 27px 28px); }
  .caderno h1 { margin:0 0 4px; font-size:26px; }
  .caderno p { margin:0 0 12px; font-size:15px; line-height:1.55; }
  textarea { width:100%; height:118px; font-family:ui-monospace,Menlo,monospace; font-size:12px;
             border:2px solid #c9b18a; border-radius:4px; padding:10px; background:rgba(255,255,255,.85);
             color:#33241a; }
  #ouvir { margin-top:12px; background:linear-gradient(#f2c41c,#d9a40a); color:#3a2a05;
           border:3px solid #a97c06; border-radius:8px; padding:12px 26px; cursor:pointer;
           font-family:Georgia,serif; font-size:17px; font-weight:bold; letter-spacing:.08em;
           box-shadow:0 5px 0 #8a6d1a; }
  #ouvir:active { transform:translateY(4px); box-shadow:0 1px 0 #8a6d1a; }
  #ouvir:disabled { opacity:.65; cursor:wait; }
  #veredito { margin-top:16px; font-size:16px; line-height:1.55; }
  #veredito .selo { display:inline-block; padding:4px 16px; border:3px solid; border-radius:4px;
                    font-weight:bold; letter-spacing:.16em; transform:rotate(-2deg); }
  .selo.promover { color:#2e7d32; border-color:#2e7d32; }
  .selo.pausar { color:#b35a08; border-color:#b35a08; }
  .selo.abortar { color:#b3261e; border-color:#b3261e; }
  .selo.aguardar { color:#46637c; border-color:#46637c; }
  table { width:100%; border-collapse:collapse; font-size:14px; margin-top:10px; }
  th,td { border-bottom:1px solid #ddd0ac; padding:5px 6px; text-align:right; }
  th:first-child,td:first-child { text-align:left; }
  footer { text-align:center; font-size:13px; color:#c9b18a; padding:0 18px 34px; }
  code { background:#2e2115; color:#f2e3c2; padding:1px 6px; border-radius:3px; }
  @media (max-width:760px){ .placa{display:none} .lampiao{left:3%} .vagonete{right:2%} }
</style>
</head>
<body>
<section class="mina" id="mina">
  <div class="arco"></div>
  <div class="tora esq"></div><div class="tora dir"></div><div class="viga"></div>
  <div class="lampiao"><div class="gancho"></div><div class="vidro"></div><div class="base"></div></div>
  <div class="placa"><b>REGRA DA MINA</b><br>Se o canário tossir,<br>ninguém desce mais fundo.<br>— capataz de plantão</div>
  <div class="corrente"></div>
  <div class="gaiola">
    <div class="cupula"></div>
    <div class="corpo">
      <div class="canario">
        <div class="rabo"></div><div class="corpinho"></div><div class="asa"></div>
        <div class="cabeca"><div class="olho"></div><div class="bico"></div></div>
        <div class="pes"></div>
      </div>
      <div class="poleiro"></div>
    </div>
    <div class="bandeja">BUSCA 5.2.0 · 10% DO TRÁFEGO</div>
  </div>
  <div class="fala" id="fala">♪ piu… ?</div>
  <div class="picareta">GALERIA 768<br>NÍVEL CANÁRIO</div>
  <div class="vagonete"><div class="carvao"></div><div class="caixa"></div>
    <div class="rodas"><i></i><i></i></div></div>
  <div class="chao"></div><div class="dormentes"></div><div class="trilho"></div>
</section>

<main class="painel">
  <div class="caderno">
    <h1>ARA 768 · Deploy Canário</h1>
    <p>Versões novas para poucos, depois para todos. Cole o JSON da rampa (etapas, critérios e o
       desempenho das coortes canário × estável) e <b>ouça o canário</b>: o ARA 768 decide
       <b>promover</b>, <b>pausar</b>, <b>abortar</b> ou <b>aguardar</b> mais amostra — com teste de
       duas proporções e a rampa restante calculada. Tudo local, em <code>127.0.0.1:7680</code>.</p>
    <textarea id="deploy" spellcheck="false">__CANARIO_DEMO__</textarea>
    <button id="ouvir" type="button">♪ OUVIR O CANÁRIO</button>
    <div id="veredito">O canário está no poleiro a 10% do tráfego. Aperte o botão para ouvir o canto.</div>
    <div id="detalhe"></div>
  </div>
</main>
<footer>ARA 768 · família 7xx Engenharia &amp; Qualidade · API local:
<code>GET /api/health</code> · <code>GET /api/demo</code> · <code>POST /api/avaliar</code> ·
nenhum dado sai da sua máquina.</footer>
<script>
const fmt = (v,c=2) => Number(v).toFixed(c).replace('.',',');
const cantos = {promover:'♪ piu-piu-piu! pode descer!', pausar:'cof… cof… segura aí!',
                abortar:'… (silêncio) TIRA TODO MUNDO!', aguardar:'zZz… ainda é cedo…'};
document.getElementById('ouvir').addEventListener('click', async (ev) => {
  const botao = ev.currentTarget; botao.disabled = true;
  const veredito = document.getElementById('veredito');
  const detalhe = document.getElementById('detalhe');
  try {
    const resp = await fetch('/api/avaliar', {method:'POST',
      headers:{'Content-Type':'application/json'},
      body: document.getElementById('deploy').value});
    const r = await resp.json();
    if (!resp.ok) throw new Error(r.erro || 'JSON inválido');
    const mina = document.getElementById('mina');
    mina.className = 'mina ' + r.decisao;
    document.getElementById('fala').textContent = cantos[r.decisao] || 'piu?';
    veredito.innerHTML = '<span class="selo '+r.decisao+'">'+r.decisao.toUpperCase()+'</span> ' +
      '<b>'+r.servico+' '+r.versao_canario+'</b> em '+fmt(r.etapa_atual_pct,0)+'% (estável '+r.versao_estavel+')<br>' +
      r.motivos.join('<br>') +
      '<br>Erro: canário <b>'+fmt(r.erro_canario_pct)+'%</b> × estável <b>'+fmt(r.erro_estavel_pct)+'%</b> ' +
      '(diferença '+fmt(r.diferenca_pp)+' pp, risco relativo '+fmt(r.risco_relativo)+'×) · ' +
      'p95 '+fmt(r.p95_razao)+'× · z='+fmt(r.z)+', p='+fmt(r.p_valor,4)+
      (r.significativo_5pct ? ' (significativo a 5%)' : ' (não significativo a 5%)') + '.';
    let html = '';
    if (r.rampa && r.rampa.length) {
      html = '<h3>Rampa restante — '+fmt(r.tempo_ate_100_min,0)+' min até 100% promovendo em cada degrau</h3>' +
        '<table><tr><th>etapa</th><th>início</th><th>requisições/h no canário</th><th>erros/h no ritmo atual</th></tr>';
      for (const d of r.rampa) html += '<tr><td>'+fmt(d.etapa_pct,0)+'%</td><td>+'+fmt(d.inicio_em_min,0)+
        ' min</td><td>'+Math.round(d.requisicoes_hora_canario)+'</td><td>'+fmt(d.erros_hora_estimado,1)+'</td></tr>';
      html += '</table>';
    }
    detalhe.innerHTML = html;
  } catch (e) {
    veredito.textContent = 'A gaiola emperrou: ' + e.message;
    detalhe.innerHTML = '';
  } finally { botao.disabled = false; }
});
</script>
</body>
</html>
`
