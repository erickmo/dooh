import { chromium } from 'playwright'; import { rr, word } from './lib.mjs';
const P='#5F1FD1',C='#FF5B3A',K='#140C22';

const ring=(x,w,h,s,c,R)=>'<path fill="'+c+'" fill-rule="evenodd" d="'+rr(x,0,w,h,R)+rr(x+s,s,w-2*s,h-2*s,Math.max(R-s,3))+'"/>';
const OS={
 now:(x,s,h,k)=>[ring(x,100,h,s,k,22),100],
 narrow:(x,s,h,k)=>[ring(x,66,h,s,k,27),66],
 round:(x,s,h,k)=>[ring(x,76,h,s,k,36),76],
 lit:(x,s,h,k,c)=>[ring(x,84,h,s,k,24)+'<path fill="'+c+'" d="'+rr(x+s+6,s+6,84-2*s-12,h-2*s-12,5)+'"/>',84],
 block:(x,s,h,k,c)=>{const w=80,g=6;return['<path fill="'+k+'" d="M'+(x+w/2-g/2)+' 0H'+(x+27)+'A27 27 0 0 0 '+x+' 27V'+(h-27)+'A27 27 0 0 0 '+(x+27)+' '+h+'H'+(x+w-27)+'A27 27 0 0 0 '+(x+w)+' '+(h-27)+'V'+(h/2+g/2)+'H'+(x+w-s)+'V'+(h-27)+'A'+(27-s)+' '+(27-s)+' 0 0 1 '+(x+w-27)+' '+(h-s)+'H'+(x+27)+'A'+(27-s)+' '+(27-s)+' 0 0 1 '+(x+s)+' '+(h-27)+'V27A'+(27-s)+' '+(27-s)+' 0 0 1 '+(x+27)+' '+s+'H'+(x+w/2-g/2)+'z"/><path fill="'+c+'" d="M'+(x+w/2+g/2)+' 0H'+(x+w-27)+'A27 27 0 0 1 '+(x+w)+' 27V'+(h/2-g/2)+'H'+(x+w-s)+'V27A'+(27-s)+' '+(27-s)+' 0 0 0 '+(x+w-27)+' '+s+'H'+(x+w/2+g/2)+'z"/>',w]},
};
// capitals from one line weight; height 72, weight s
export const caps=(ink,scr,{s=15,mode='A'}={})=>{const h=72,a=s/2,t=a,b=h-a;let x=0,o='';const L=(d,c=ink)=>{o+='<path d="'+d+'" fill="none" stroke="'+c+'" stroke-width="'+s+'" stroke-linejoin="miter" stroke-linecap="butt"/>'};const g=13;
 L('M'+x+' '+t+'h58M'+(x+29)+' '+t+'V'+h);x+=58+g-7; // T
 L('M'+(x+a)+' '+h+'V'+(t+22)+'Q'+(x+a)+' '+t+' '+(x+a+22)+' '+t+'h4Q'+(x+52)+' '+t+' '+(x+52)+' '+(t+22)+'V'+h+(mode==='A'?'M'+(x+a)+' '+(t+34)+'H'+(x+52):''));x+=52+a+g; // A
 L('M'+(x+a)+' '+h+'V'+(t+16)+'Q'+(x+a)+' '+t+' '+(x+a+16)+' '+t+'H'+(x+66)+'Q'+(x+82)+' '+t+' '+(x+82)+' '+(t+16)+'V'+h+'M'+(x+a+37)+' '+t+'V'+h);x+=82+a+g; // M
 L('M'+(x+a)+' '+h+'V'+t+'H'+(x+34)+'Q'+(x+52)+' '+t+' '+(x+52)+' '+(t+20)+'T'+(x+34)+' '+(t+40)+'H'+(x+a));x+=52+a+g-3; // P
 L('M'+(x+a)+' 0V'+h);x+=s+g; // I
 L('M'+(x+a)+' 0V'+(b-16)+'Q'+(x+a)+' '+b+' '+(x+a+16)+' '+b+'H'+(x+44));x+=44+g-2; // L
 L('M'+(x+a)+' '+h+'V'+(t+22)+'Q'+(x+a)+' '+t+' '+(x+a+22)+' '+t+'h4Q'+(x+52)+' '+t+' '+(x+52)+' '+(t+22)+'V'+h);x+=52+a+g; // N
 const D=OS[globalThis.OV||'narrow'](x,s,h,ink,globalThis.OC||scr);o+=D[0];const w=D[1];x+=w;return{o,w:x}};
const svg=(i,w,h=72)=>'<svg xmlns="http://www.w3.org/2000/svg" viewBox="'+(w===160?'0 0 160 160':'-2 -2 '+(Math.ceil(w)+4)+' '+(h+4))+'">'+i+'</svg>';
// growing screens from one corner; 100x100
export const grow=(a,b,c)=>'<path fill="'+a+'" d="M0 17Q0 6 11 6H78Q100 6 100 28V83Q100 94 89 94H85V37Q85 21 69 21H0z"/><path fill="'+b+'" d="M0 32H59Q74 32 74 47V94H59V57Q59 47 49 47H0z"/><path fill="'+c+'" d="'+rr(0,58,48,36,9)+'"/>';
export const step=(a,b,c)=>'<path fill="'+a+'" d="'+rr(18,2,82,58,13)+'"/><path fill="#fff" d="'+rr(4,28,66,48,13)+'"/><path fill="'+b+'" d="'+rr(9,33,56,38,10)+'"/><path fill="#fff" d="'+rr(-5,58,42,42,12)+'"/><path fill="'+c+'" d="'+rr(0,63,32,31,8)+'"/>';

import fs from 'node:fs'; const O='/home/mo/dev/dooh/logo-2026-12-23/v6'; fs.mkdirSync(O,{recursive:true});
const q=(c,x,y,w,h,a,b,d,e)=>'<path fill="'+c+'" d="M'+(x+a)+' '+y+'H'+(x+w-b)+'a'+b+' '+b+' 0 0 1 '+b+' '+b+'V'+(y+h-d)+'a'+d+' '+d+' 0 0 1 '+-d+' '+d+'H'+(x+e)+'a'+e+' '+e+' 0 0 1 '+-e+' '+-e+'V'+(y+a)+'a'+a+' '+a+' 0 0 1 '+a+' '+-a+'z"/>';

// 112 wide. Gap 7. T = header + stem in one path, inner corners round 5.
const Tp=(c,bot,foot)=>'<path fill="'+c+'" d="M14 0H98A14 14 0 0 1 112 14V19a4 4 0 0 1-4 4H76a4 4 0 0 0-4 4V'+(foot?(bot-11)+'H83a5.500 5.500 0 0 1 0 11H29a5.500 5.500 0 0 1 0-11H40':(bot-4)+'a4 4 0 0 1-4 4H44a4 4 0 0 1-4-4')+'V27a4 4 0 0 0-4-4H4a4 4 0 0 1-4-4V14A14 14 0 0 1 14 0z"/>';
const sides=(b,c,y2)=>q(b,0,30,33,y2-30,4,4,4,14)+q(c,79,30,33,y2-30,4,4,14,4);

const sym=(o,m,c)=>Tp(o,92,1)+sides(m,c,72);
const B='#9A6BF2',S=15.5;
const full=(o,m,c,k)=>{const w=caps(k,k,{s:S});return svg('<g>'+sym(o,m,c)+'</g><g transform="translate(140 12.800) scale(1.1)">'+w.o+'</g>',140+w.w*1.1,92)};
const icon=(bg,o,m,c)=>svg('<path fill="'+bg+'" d="'+rr(0,0,160,160,36)+'"/><g transform="translate(24 34)">'+sym(o,m,c)+'</g>',160,160);
const F={'tampilno-on-light':full(P,B,C,K),'tampilno-on-dark':full('#FFFFFF',B,C,'#FFFFFF'),'tampilno-on-purple':full('#FFFFFF','#C9B2F7',C,'#FFFFFF'),'tampilno-one-color-dark':full(K,K,K,K),'tampilno-one-color-white':full('#FFFFFF','#FFFFFF','#FFFFFF','#FFFFFF'),'tampilno-icon':icon(P,'#FFFFFF','#C9B2F7',C),'tampilno-symbol':svg(sym(P,B,C),112,92)};
for(const[k,v]of Object.entries(F))fs.writeFileSync(O+'/'+k+'.svg',v);
const old='data:image/webp;base64,'+fs.readFileSync('/home/mo/dev/dooh/src/frontend/dashboard/src/assets/tampilno-logo.webp','base64');const I=F['tampilno-icon'],X=(k,w)=>'<span style="width:'+w+'px">'+F['tampilno-'+k]+'</span>';
const b=await chromium.launch({ executablePath: '/home/mo/.cache/ms-playwright/chromium-1260/chrome-linux64/chrome' });const p=await b.newPage({viewport:{width:1400,height:300}});
await p.setContent('<style>body{margin:0;padding:28px;font:14px sans-serif;color:#665d70}.g{display:grid;grid-template-columns:repeat(12,1fr);gap:14px}.g>div{border-radius:16px;background:#f5f2f7;display:flex;align-items:center;justify-content:center;gap:22px;height:200px;position:relative}small{position:absolute;left:16px;top:12px}svg{display:block}</style><div class="g"><div style="grid-column:span 12;height:360px;background:#fff;border:1px solid #e6e1ec">'+X('on-light',860)+'</div><div style="grid-column:span 12;height:190px;gap:54px;background:#fff;border:1px solid #e6e1ec"><small>How it is built</small>'+[['Content blocks',q(P,0,0,112,23,14,14,4,4)+q(P,40,30,32,42,4,4,4,4)+sides(B,C,72)],['One display',Tp('#D9D2E6',92,1)+sides('#D9D2E6','#D9D2E6',72)],['T for Tampilno',Tp(P,92,1)+sides('#E9E4F0','#E9E4F0',72)],['Logo',sym(P,B,C)]].map(([t,m])=>'<div style="text-align:center"><span style="width:112px;display:block;margin:0 auto 10px">'+svg(m,112,92)+'</span>'+t+'</div>').join('<b style="font-size:24px;color:#b9b0c6">+</b>').replace(/\+<\/b>(?=(?!.*\+<\/b>))/,'=</b>')+'</div><div style="grid-column:span 6"><small>Now</small><img src="'+old+'" height=60></div><div style="grid-column:span 6"><small>New</small>'+X('on-light',430)+'</div><div style="grid-column:span 5;background:#140c22">'+X('on-dark',390)+'</div><div style="grid-column:span 4;background:'+P+'">'+X('on-purple',310)+'</div><div style="grid-column:span 3">'+[104,32,16].map(w=>X('icon',w)).join('')+'</div><div style="grid-column:span 4"><small>One color</small>'+X('one-color-dark',290)+'</div><div style="grid-column:span 4;background:'+C+'">'+X('one-color-white',290)+'</div><div style="grid-column:span 4;background:#fff;border:1px solid #e6e1ec"><small>Sidebar size</small>'+X('on-light',136)+'</div></div>');
await p.screenshot({path:O+'/logo-sheet.png',fullPage:true});await p.setContent('<body style="margin:20px"><div style="width:1360px">'+F['tampilno-on-light']+'</div>');await p.screenshot({path:'zoom6.png'});await b.close();
