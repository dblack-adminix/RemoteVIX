<script>
 import {createEventDispatcher,onMount} from 'svelte';
 import {BrowserOpenURL} from '../wailsjs/runtime/runtime';
 import {CheckForUpdates,InstallUpdate,ProgramInfo} from '../wailsjs/go/main/App';
 import brand from './assets/images/trivix.png';
 export let section='';
 const dispatch=createEventDispatcher();
 const labels={about:'О программе',updates:'Проверить обновления',guide:'Руководство'};
 let info=null,result=null,error='',checking=false,installing=false,confirmInstall=false;
 onMount(async()=>{try{info=await ProgramInfo()}catch(e){error=String(e)}});
 function website(){if(info?.Website)BrowserOpenURL(info.Website)}
 async function check(){
  if(checking||installing)return;
  confirmInstall=false;
  checking=true;result=null;error='';
  try{result=await CheckForUpdates()}catch(e){error=String(e)}finally{checking=false}
 }
 async function update(){
  if(installing)return;
  installing=true;confirmInstall=false;error='';
  try{await InstallUpdate(result.Version)}catch(e){error=String(e);installing=false}
 }
 $: if(section==='updates')check();
</script>

{#if section}<div class="overlay">
 <section class="help" role="dialog" aria-label="Справка RemoteVIX">
  <header><h2>Справка</h2><button aria-label="Закрыть справку" on:click={()=>dispatch('close')}>×</button></header>
  <div class="links">
   {#each Object.entries(labels) as [id,label]}<button class:chosen={section===id} on:click={()=>dispatch('section',id)}>{label}</button>{/each}
   <button disabled={!info?.Website} on:click={website}>Веб-сайт ↗</button>
  </div>
  {#if section==='about'}
   <div class="identity"><img src={brand} width="52" height="52" alt=""><div><strong>RemoteVIX</strong><div>Версия {info?.Version||'…'}</div></div></div>
   <p>Менеджер SSH- и RDP-подключений для Windows. Подключения организуются в папки, сеансы открываются во вкладках.</p>
  {:else if section==='updates'}
   <h3>Обновления RemoteVIX</h3>
   <p>Установлена версия {info?.Version||'…'}.</p>
   {#if checking}<p role="status">Проверяю релизы GitHub…</p>
   {:else if result?.Available}
    <p role="status">Доступна версия {result.Version}.</p>
    {#if result.CanInstall && !confirmInstall}
     <button class="primary" disabled={installing} on:click={()=>confirmInstall=true}>Обновить</button>
    {/if}
    <button on:click={()=>BrowserOpenURL(result.URL)}>Открыть релиз ↗</button>
    {#if confirmInstall}
     <p>После загрузки RemoteVIX закроется. Открытые SSH- и RDP-сеансы завершатся. Продолжить?</p>
     <button on:click={()=>confirmInstall=false}>Отмена</button>
     <button class="primary" on:click={update}>Скачать и запустить установщик</button>
    {/if}
    {#if installing}<p role="status">Скачиваю и проверяю установщик…</p>{/if}
   {:else if result}<p role="status">У вас актуальная версия.</p>{/if}
   {#if error}<p class="problem" role="alert">{error}</p>{/if}
   {#if !checking&&!installing&&!confirmInstall}<button on:click={check}>Проверить снова</button>{/if}
  {:else}
   <h3>Подключения и папки</h3>
   <p>Нажмите «＋ Подключение», выберите SSH или RDP и сохраните профиль. Двойной щелчок открывает его во вкладке. Перетаскивайте профиль на нужную папку. Ctrl+K открывает поиск.</p>
   <h3>SSH и RDP</h3>
   <p>В SSH выделение левой кнопкой копирует текст, правая кнопка вставляет. RDP открывает рабочий стол внутри вкладки.</p>
   <h3>Облачное хранилище</h3>
   <p>Откройте кнопку облака внизу слева. Поддерживаются S3, WebDAV и RemoteVIX Cloud. На другом ПК используйте тот же адрес и пароль шифрования. При конфликте выберите, какую копию сохранить.</p>
   <h3>Импорт и экспорт</h3>
   <p>Через «Импорт XML» можно перенести папки и подключения mRemoteNG. «Экспорт XML» сохраняет каталог для переноса или резервной копии.</p>
  {/if}
 </section>
</div>{/if}
<style>
 .help{width:min(650px,94vw);max-height:88vh;overflow:auto;padding:20px 24px;border-radius:12px;background:white}.help h2{margin:0}.links{display:flex;flex-wrap:wrap;gap:6px;border-bottom:1px solid #d5e0e0;padding:12px 0}.chosen{background:#e2f0ef}.identity{display:flex;align-items:center;gap:12px;margin-top:18px}.identity strong{font-size:22px}.help p{line-height:1.55}.problem{color:#a03928}
</style>
