<script>
 import {onMount,tick} from 'svelte';
 import {Connect,RDPLayout,CloseSession} from '../wailsjs/go/main/App';
 import {EventsOn,EventsOff} from '../wailsjs/runtime/runtime';
 export let tab,profile,active;
 let panel,ready=false,disposed=false,error='';
 let syncing=false,pending=false;
 function bounds(){
   const r=panel.getBoundingClientRect(), scale=window.devicePixelRatio;
   return {X:Math.round(r.left*scale),Y:Math.round(r.top*scale),Width:Math.round(r.width*scale),Height:Math.round(r.height*scale),Visible:active};
 }
 async function layout(){
   if(!ready||disposed)return;
   pending=true;
   if(syncing)return;
   syncing=true;
   try{while(pending&&!disposed){pending=false;await RDPLayout(tab,bounds())}}
   catch(e){error=String(e)}finally{syncing=false}
 }
 function afterVisibilityChange(visible){ if(panel && (visible || ready)) tick().then(layout); }
 $: afterVisibilityChange(active);
 onMount(()=>{
   EventsOn('rdp-ended-'+tab,message=>{error=message;ready=false});
   const observer=new ResizeObserver(layout);observer.observe(panel);
   window.addEventListener('resize',layout);
   const b=bounds();
   Connect(profile.ID,tab,b.Width,b.Height).then(()=>{
     if(disposed){CloseSession(tab);return}
     ready=true;layout()
   }).catch(e=>error=String(e));
   return ()=>{disposed=true;observer.disconnect();window.removeEventListener('resize',layout);EventsOff('rdp-ended-'+tab);CloseSession(tab)};
 });
</script>
<div class="session" hidden={!active}>
 <div class="session-info">{profile.Host} · {profile.Port}<span>RDP</span></div>
 <div class="desktop" bind:this={panel}>{#if error}<p role="alert">{error}</p>{:else}<p>Подключение к рабочему столу…</p>{/if}</div>
</div>
<style>.desktop{flex:1;min-height:0;color:#d4e5e6}.desktop p{padding:10px 18px}</style>

