<script>
 import {onMount,createEventDispatcher} from 'svelte';
 import {CloudSettings,SaveCloud,ResumeCloud,SyncCloud} from '../wailsjs/go/main/App';

 export let visible=false,editing=false,revision=0;
 const dispatch=createEventDispatcher();
 const names={webdav:'WebDAV',s3:'S3',remotevix:'RemoteVIX Cloud'};
 const blank=provider=>({Provider:provider,Endpoint:'',Region:'us-east-1',User:'',AccessSecret:'',VaultPassword:''});
 let saved=null,form=blank('s3'),busy=false,message='',failure='',confirm='',syncing=false,ready=false;
 let pending=false,stopped=false;

 function resetForm(){form=saved?.Configured?{...saved}:blank('s3');confirm=''}
 onMount(()=>{
   (async()=>{try{saved=await CloudSettings();resetForm();schedule()}catch(e){failure=String(e)}})();
   const timer=setInterval(schedule,15000);
   window.addEventListener('online',schedule);
   return ()=>{stopped=true;clearInterval(timer);window.removeEventListener('online',schedule)};
 });
 function schedule(){if(saved?.Configured&&!saved.Paused&&!stopped)pending=true}
 $: if(revision>0)schedule();
 $: if(pending&&!editing&&!busy&&!syncing&&!confirm){pending=false;sync('auto')}
 $: dispatch('state',{
   label:saved?.Paused?'Автономный режим':saved?.Configured?names[saved.Provider]:'Локальный каталог',
   syncing,ready,error:failure,
   detail:failure|| (syncing?'Синхронизация…':message||(saved?.Paused?'Облачная синхронизация отключена для этого запуска':'Настройки облачного хранилища'))
 });
 async function save(){
   busy=true;failure='';ready=false;
   try{
     await SaveCloud(form);
     saved=await CloudSettings();
     resetForm();
     message=saved.Paused?'Настройки сохранены. Можно включить синхронизацию.':'Настройки сохранены';
     schedule();
   }catch(e){failure=String(e)}finally{busy=false}
 }
 async function sync(mode){
   if(syncing||stopped)return;
   syncing=true;confirm='';
   try{
     const result=await SyncCloud(mode);
     failure='';
     ready=true;
     message=result||'Каталог синхронизирован';
     if(result==='Каталог загружен из облака')dispatch('updated');
   }catch(e){failure=String(e);ready=false}finally{syncing=false}
 }
 async function resume(){
   busy=true;failure='';
   try{
     await ResumeCloud();
     saved=await CloudSettings();
     confirm='';
     schedule();
   }catch(e){failure=String(e)}finally{busy=false}
 }
 function close(){resetForm();dispatch('close')}
</script>
{#if visible}<div class="overlay"><div class="cloud" role="dialog" aria-label="Облачное хранилище">
<header><h2>Облачное хранилище</h2><button aria-label="Закрыть" on:click={close}>×</button></header>
{#if saved?.Paused}<p role="status">Синхронизация приостановлена. Здесь можно добавить или сменить хранилище, затем включить обмен.</p>{:else}
<p>Основной каталог синхронизируется после изменений и проверяет облако каждые 15 секунд.</p>{/if}
<form on:submit|preventDefault={save}>
<label>Хранилище<select value={form.Provider} on:change={e=>{form=e.currentTarget.value===saved?.Provider?{...saved}:blank(e.currentTarget.value);confirm=''}}><option value="webdav">WebDAV</option><option value="s3">S3</option><option value="remotevix">Сервер RemoteVIX</option></select></label>
<label>{form.Provider==='remotevix'?'URL сервера':'Полный URL файла в хранилище'}<input type="url" required bind:value={form.Endpoint} placeholder={form.Provider==='remotevix'?'https://cloud.example.ru':form.Provider==='s3'?'https://s3.example.ru/bucket/catalog.rvx':'https://dav.example.ru/folder/catalog.rvx'}></label>
{#if form.Provider==='s3'}<label>Регион S3<input required bind:value={form.Region}></label>{/if}
<div class="pair"><label>{form.Provider==='s3'?'Access Key ID':'Логин'}<input required bind:value={form.User}></label><label>{form.Provider==='s3'?'Secret Access Key':'Пароль сервера'}<input type="password" autocomplete="new-password" bind:value={form.AccessSecret} placeholder={form.Configured?'Сохранён':''}></label></div>
<label>Пароль шифрования каталога<input type="password" autocomplete="new-password" bind:value={form.VaultPassword} placeholder={form.Configured?'Сохранён':'Одинаковый на ваших компьютерах'}></label>
<button disabled={busy||syncing}>Сохранить настройки</button></form>
{#if saved?.Configured}
 <div class="sync">
  <strong>Сохранённое подключение · {names[saved.Provider]}</strong><small>{saved.Endpoint}</small>
  <div class="actions">
   {#if saved.Paused}
    <button class="primary" disabled={busy||!!confirm} on:click={()=>confirm='resume'}>Включить синхронизацию</button>
   {:else}
    <button disabled={busy||syncing} on:click={schedule}>Синхронизировать</button>
    <button disabled={busy||syncing} on:click={()=>confirm='push'}>Отправить</button>
    <button disabled={busy||syncing} on:click={()=>confirm='pull'}>Загрузить</button>
   {/if}
  </div>
 </div>
{/if}
{#if confirm}
 <p>{confirm==='resume'?'Включить автоматический обмен с указанным хранилищем? Каталог и сохранённые пароли шифруются перед отправкой.':confirm==='push'?'Заменить облачный каталог текущей локальной копией, включая пароли?':'Заменить локальные папки, подключения и пароли облачной копией?'}</p>
 <div class="actions"><button disabled={busy} on:click={()=>confirm=''}>Отмена</button><button class="primary" disabled={busy} on:click={()=>confirm==='resume'?resume():sync(confirm)}>Подтвердить</button></div>
{/if}
{#if syncing}<p role="status">Синхронизация…</p>{:else if message}<p role="status">{message}</p>{/if}{#if failure}<p class="failure" role="alert">{failure}</p>{/if}
</div></div>{/if}
<style>.cloud{width:min(510px,94vw);max-height:92vh;overflow:auto;background:white;border-radius:12px;padding:20px 24px}.cloud h2{margin:0}.cloud form{width:auto;padding:0;border:0;max-height:none;overflow:visible}.cloud small{letter-spacing:0;font:12px "Segoe UI";overflow-wrap:anywhere}.sync{margin-top:16px;border-top:1px solid #d5dfe0;padding-top:12px;display:grid;gap:6px}.failure{color:#a03928}.cloud header button{border:0}.actions{display:flex;gap:8px}</style>
