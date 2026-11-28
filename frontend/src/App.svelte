<script>
 import {onMount,tick} from 'svelte';
 import {ImportXML,ExportXML,ChooseImport,SetFolderIcon,FolderTree,AddFolder,Profiles,Save,MoveProfile,Delete,DeleteFolder} from '../wailsjs/go/main/App';
 import {flattenFolders} from './folderTree';
 import Glyph from './Glyph.svelte';
 import IconPicker from './IconPicker.svelte';
 import Cloud from './Cloud.svelte';
 import Help from './Help.svelte';
 let helpSection='';
 let cloudOpen=false,cloudRevision=0,cloudState={label:"Локальный каталог"};
 import Desktop from './Desktop.svelte';
 import brandIcon from './assets/images/trivix.png';
 import TreeProfile from './TreeProfile.svelte';
 import Session from './Session.svelte';
 let groups=[],folderName=null,profiles=[],query='',group=null,form=null,error='',search,active='',tabs=[],remove=null,notice='',busy=false;
 const blank=()=>({ID:'',Name:'',Folder:group||'',Host:'',User:'',Protocol:'SSH',Port:22});
 let transfer='',file='',key='',withSecrets=false,needsKey=false,iconFolder=null,folderIcon='';
 const fallback=p=>p.Protocol==='SSH'?'terminal':'desktop';
 async function chooseTransfer(mode){
  error='';notice='';key='';needsKey=false;withSecrets=mode==='import';
  try {file=mode==='import'?await ChooseImport():'';if(mode==='export'||file)transfer=mode}
  catch(e){error=String(e)}
 }
 async function finishTransfer(){
  busy=true;error='';
  try {
   if(transfer==='export'){const saved=await ExportXML(key,withSecrets);if(!saved)return;notice='Экспорт завершён: '+saved}
   else{const r=await ImportXML(file,key,withSecrets);cloudRevision++;await reload(true);group=null;query='';active='';notice='Импорт завершён. Папок: '+r.Folders+', новых профилей: '+r.Added+', уже в каталоге: '+r.Existing+', пропущено: '+r.Skipped+', перенесено паролей: '+r.Passwords+(r.WithoutHost?', без адреса: '+r.WithoutHost:'')}
   transfer='';key='';
  } catch(e){error=String(e);if(transfer==='import'&&error.includes('Введите мастер-пароль'))needsKey=true}finally{busy=false}
 }
 async function saveFolderIcon(){busy=true;try{await SetFolderIcon(iconFolder.ID,folderIcon);cloudRevision++;await reload();iconFolder=null}catch(e){error=String(e)}finally{busy=false}}
 let parent='',collapsed=new Set();
 $: tree=flattenFolders(groups,collapsed);
 $: paths=new Map(tree.map(f=>[f.ID,f.path]));
 const groupName=(id,paths)=>paths.get(id)||id||'Без папки';
 function toggle(id){const next=new Set(collapsed);if(next.has(id))next.delete(id);else next.add(id);collapsed=next}
 let draggedProfile=null,dropFolderID=null,movingProfile=false;
 const profileDragType='application/x-remotevix-profile';

 function startProfileDrag(event,profile){
  if(busy||movingProfile||!event.dataTransfer){event.preventDefault();return}
  draggedProfile=profile;
  event.dataTransfer.effectAllowed='move';
  event.dataTransfer.setData(profileDragType,profile.ID);
 }
 function finishProfileDrag(){draggedProfile=null;dropFolderID=null}
 function canDrop(folder){return draggedProfile!==null&&draggedProfile.Folder!==folder}
 function dragOverFolder(event,folder){
  if(!canDrop(folder))return;
  event.preventDefault();
  event.dataTransfer.dropEffect='move';
  dropFolderID=folder;
 }
 function dragLeftFolder(event,folder){
  if(dropFolderID===folder&&!event.currentTarget.contains(event.relatedTarget))dropFolderID=null;
 }
 async function dropProfile(event,folder){
  if(!canDrop(folder))return;
  event.preventDefault();
  const profile=draggedProfile;
  if(event.dataTransfer.getData(profileDragType)!==profile.ID)return;
  movingProfile=true;
  finishProfileDrag();
  error='';notice='';
  try {
   await MoveProfile(profile.ID,profile.Folder,folder);
   cloudRevision++;
   const next=new Set(collapsed);
   next.delete(folder);
   collapsed=next;
   await reload();
   notice='«'+profile.Name+'» перенесено в «'+groupName(folder,paths)+'»';
  }catch(e){error=String(e);await reload().catch(()=>{})}
  finally{movingProfile=false}
 }
 function newFolder(){error='';parent=group||'';folderIcon='';folderName=''}
 function selectFolder(id){active='';group=id;query=''}

 async function addFolder(){
 busy=true;try{const name=folderName.trim();const id=await AddFolder(parent,name);cloudRevision++;if(folderIcon)await SetFolderIcon(id,folderIcon);let next=new Set(collapsed);const byID=new Map(groups.map(f=>[f.ID,f]));for(let key=parent;key;key=byID.get(key)?.Parent)next.delete(key);collapsed=next;await reload();group=id;active='';query='';folderName=null}catch(e){error=String(e)}finally{busy=false}
 }
 function indexProfiles(list) {
  const folders=new Map();
  for(const profile of list){
   const folder=profile.Folder||'';
   if(!folders.has(folder))folders.set(folder,[]);
   folders.get(folder).push(profile);
  }
  return folders;
 }
 $: byFolder=indexProfiles(profiles);
 $: catalogRows=group===null?profiles:(byFolder.get(group)||[]);
 $: searchText=query.trim().toLowerCase();
 $: filtered=searchText?catalogRows.filter(p=>[p.Name,p.Host,groupName(p.Folder,paths),p.User].join(' ').toLowerCase().includes(searchText)):catalogRows;
 async function reload(collapseAll=false){
  [profiles,groups]=await Promise.all([Profiles(),FolderTree()]);
  if(collapseAll)collapsed=new Set(['',...groups.map(f=>f.ID)]);
 }
 onMount(()=>{reload(true).catch(e=>error=String(e))});
 function edit(p){error='';notice='';form={...(p||blank()),Password:'',ClearPassword:false}}
 async function save(){busy=true;try{await Save(form);cloudRevision++;form=null;await reload()}catch(e){error=String(e)}finally{busy=false}}
 function askDeleteFolder(f){
   const ids=new Set([f.ID]);
   for(const node of tree)if(ids.has(node.Parent))ids.add(node.ID);
   remove={folder:true,ID:f.ID,Name:f.path,count:ids.size,profiles:profiles.filter(p=>ids.has(p.Folder)).length};
 }
 async function del(){
  if(!remove||busy)return;
  busy=true;
  try{
   if(remove.folder)await DeleteFolder(remove.ID,remove.count,remove.profiles);
   else await Delete(remove.ID);
   cloudRevision++;
   remove=null;await reload();
   if(group&&!groups.some(f=>f.ID===group))group=null;
  }catch(e){remove=null;error=String(e);await reload()}finally{busy=false}
 }
 function connect(p){error='';notice='';
 const id=crypto.randomUUID();tabs=[...tabs,{id,p}];active=id}
 function close(id){tabs=tabs.filter(t=>t.id!==id);if(active===id)active=tabs[tabs.length-1]?.id||''}
 async function keys(e){if(e.ctrlKey&&e.key.toLowerCase()==='k'){e.preventDefault();active='';await tick();search?.focus()}if(e.key==='Escape'){helpSection='';form=null;remove=null;folderName=null;iconFolder=null;transfer='';key=''}}
</script>
<svelte:window on:keydown={keys}/>
<aside><div class="brand"><img class="brand-icon" src={brandIcon} alt="" width="42" height="42"/>Remote<span>VIX</span></div><small>РАБОЧЕЕ ПРОСТРАНСТВО</small>
<button class:selected={group===null} on:click={()=>{active='';group=null}}>▤　Все подключения <b>{profiles.length}</b></button>
<small>ПАПКИ</small><button on:click={newFolder}>＋ Новая папка</button>
<div class="branch">
 {#if byFolder.has('')}<button class="twisty" aria-label={(collapsed.has('')?'Развернуть ':'Свернуть ')+'Без папки'} aria-expanded={!collapsed.has('')} on:click={()=>toggle('')}>{collapsed.has('')?'▸':'▾'}</button>{:else}<span class="spacer"></span>{/if}
 <button class="folder" class:selected={group===''} class:drop-target={dropFolderID===''} on:dragover={e=>dragOverFolder(e,'')} on:dragleave={e=>dragLeftFolder(e,'')} on:drop={e=>dropProfile(e,'')} on:click={()=>selectFolder('')}><Glyph name="folder"/> Без папки</button>
</div>
{#if !collapsed.has('')}{#each (byFolder.get('')||[]) as p (p.ID)}<TreeProfile profile={p} on:dragstart={e=>startProfileDrag(e,p)} on:dragend={finishProfileDrag} on:select={()=>selectFolder('')} on:connect={()=>connect(p)} on:edit={()=>edit(p)} on:remove={()=>remove=p}/>{/each}{/if}
{#each tree.filter(f=>f.visible) as f (f.ID)}
 <div class="branch" style={'margin-left:'+Math.min(f.depth*12,80)+'px'}>
 {#if f.hasChildren || byFolder.has(f.ID)}
 <button class="twisty" aria-label={(collapsed.has(f.ID)?'Развернуть ':'Свернуть ')+f.path} aria-expanded={!collapsed.has(f.ID)} on:click={()=>toggle(f.ID)}>{collapsed.has(f.ID)?'▸':'▾'}</button>
 {:else}<span class="spacer"></span>{/if}
 <button class="folder" class:selected={group===f.ID} class:drop-target={dropFolderID===f.ID} on:dragover={e=>dragOverFolder(e,f.ID)} on:dragleave={e=>dragLeftFolder(e,f.ID)} on:drop={e=>dropProfile(e,f.ID)} title={f.path} on:click={()=>selectFolder(f.ID)}><Glyph name={f.Icon}/> <span>{f.Name}</span></button><button class="paint" title="Изменить иконку папки" aria-label={'Иконка папки '+f.Name} on:click={()=>{iconFolder=f;folderIcon=f.Icon||'';error=''}}>✎</button><button class="paint" title="Удалить папку" aria-label={'Удалить папку '+f.path} on:click={()=>askDeleteFolder(f)}>×</button></div>
 {#if !collapsed.has(f.ID)}{#each (byFolder.get(f.ID)||[]) as p (p.ID)}
 <TreeProfile profile={p} on:dragstart={e=>startProfileDrag(e,p)} on:dragend={finishProfileDrag} indent={Math.min(24+f.depth*12,96)} on:select={()=>selectFolder(f.ID)} on:connect={()=>connect(p)} on:edit={()=>edit(p)} on:remove={()=>remove=p}/>
 {/each}{/if}
{/each}
<footer><button class="storage" title={cloudState.detail||"Облачное хранилище"} on:click={()=>cloudOpen=true}>☁　{cloudState.label}{cloudState.error?" · !":cloudState.syncing?" · ↻":cloudState.ready?" · ✓":""}</button></footer></aside>
<main><nav><button class:current={!active} on:click={()=>active=''}>Каталог</button>{#each tabs as t (t.id)}<div class:current={active===t.id}><button on:click={()=>active=t.id}><Glyph name={t.p.Icon} fallback={fallback(t.p)} size={16}/> {t.p.Name}</button><button aria-label="Закрыть вкладку" on:click={()=>close(t.id)}>×</button></div>{/each}<button class="help-nav" on:click={()=>helpSection='about'}>Справка</button></nav>
{#if !active}<section><header><div><small>КАТАЛОГ СЕРВЕРОВ</small><h1>{group===null?'Подключения':groupName(group,paths)}</h1></div><div class="tools"><button on:click={()=>chooseTransfer('import')}>Импорт XML</button><button on:click={()=>chooseTransfer('export')}>Экспорт XML</button><button class="primary" on:click={()=>edit(null)}>＋ Подключение</button></div></header>
{#if notice}<p class="notice" role="status">{notice}</p>{/if}<label class="search">⌕ <input bind:this={search} bind:value={query} placeholder="Поиск по названию, адресу или папке"><kbd>Ctrl K</kbd></label>
<div class="list"><div class="columns"><span>ПОДКЛЮЧЕНИЕ</span><span>ПРОТОКОЛ</span><span>ДЕЙСТВИЯ</span></div>
{#each filtered as p (p.ID)}<article on:dblclick={()=>connect(p)}><div class="server" draggable="true" on:dragstart={e=>startProfileDrag(e,p)} on:dragend={finishProfileDrag}><strong><Glyph name={p.Icon} fallback={fallback(p)}/> {p.Name}</strong><label>{p.Host} · {groupName(p.Folder,paths)}</label></div><em>{p.Protocol}</em><div class="actions"><button title="Подключиться" on:click={()=>connect(p)}>Открыть</button><button title="Изменить" on:click={()=>edit(p)}>✎</button><button title="Удалить" on:click={()=>remove=p}>×</button></div></article>{:else}
<div class="empty"><i>⌁</i><h2>{profiles.length?'Подключения не найдены':'Первое подключение'}</h2><p>{profiles.length?'Измените запрос или выберите другую папку.':'Добавьте SSH-сервер или удалённый рабочий стол.'}</p>{#if !profiles.length}<button on:click={()=>edit(null)}>Создать профиль</button>{/if}</div>{/each}</div>
</section>{/if}
{#each tabs as t (t.id)}{#if t.p.Protocol==="RDP"}<Desktop tab={t.id} profile={t.p} active={active===t.id && folderName===null && !form && !remove && !iconFolder && !transfer && !cloudOpen && !helpSection}/>{:else}<Session tab={t.id} profile={t.p} active={active===t.id}/>{/if}{/each}</main>
{#if form}<div class="overlay"><form on:submit|preventDefault={save}><h2>{form.ID?'Изменить подключение':'Новое подключение'}</h2>
<label>Название<input required bind:value={form.Name} placeholder="Сервер разработки"></label>
<label>Папка<select bind:value={form.Folder}><option value="">Без папки</option>{#each tree as f}<option value={f.ID}>{f.path}</option>{/each}</select></label>
<div class="pair"><label>Протокол<select bind:value={form.Protocol} on:change={e=>form.Port=e.currentTarget.value==='SSH'?22:3389}><option>SSH</option><option>RDP</option></select></label><label>Порт<input type="number" min="1" max="65535" required bind:value={form.Port}></label></div>
<IconPicker bind:value={form.Icon}/><label>Адрес<input required bind:value={form.Host} placeholder="Имя хоста или IP"></label>
<label>Логин<input autocomplete="off" bind:value={form.User}></label>
<label>Пароль<input type="password" autocomplete="new-password" bind:value={form.Password} placeholder={form.HasPassword && !form.ClearPassword?'Пароль сохранён':'Необязательно'}></label>
{#if form.HasPassword && !form.Password}<label class="clear-pass"><input type="checkbox" bind:checked={form.ClearPassword}> Удалить сохранённый пароль</label>{/if}
<div class="buttons"><button type="button" on:click={()=>form=null}>Отмена</button><button class="primary" disabled={busy}>Сохранить</button></div></form></div>{/if}
{#if folderName!==null}<div class="overlay"><form on:submit|preventDefault={addFolder}><h2>Новая папка</h2><label>Родительская папка<select bind:value={parent}><option value="">Верхний уровень</option>{#each tree as f}<option value={f.ID}>{f.path}</option>{/each}</select></label><IconPicker kind="folder" bind:value={folderIcon}/><label>Название папки<input required bind:value={folderName}></label><div class="buttons"><button type="button" on:click={()=>folderName=null}>Отмена</button><button class="primary" disabled={busy}>Создать</button></div></form></div>{/if}
{#if remove}<div class="overlay"><form on:submit|preventDefault={del}><h2>Удалить {remove.folder?'папку':'подключение'} «{remove.Name}»?</h2>{#if remove.folder}<p>Вложенных папок: {remove.count-1}. Подключений: {remove.profiles}. Сохранённые пароли этих подключений также будут удалены.</p>{/if}<div class="buttons"><button type="button" on:click={()=>remove=null}>Отмена</button><button disabled={busy}>Удалить</button></div></form></div>{/if}
{#if iconFolder}<div class="overlay"><form on:submit|preventDefault={saveFolderIcon}><h2>Иконка папки «{iconFolder.Name}»</h2><IconPicker kind="folder" bind:value={folderIcon}/><div class="buttons"><button type="button" on:click={()=>iconFolder=null}>Отмена</button><button class="primary" disabled={busy}>Сохранить</button></div></form></div>{/if}
{#if transfer}<div class="overlay"><form on:submit|preventDefault={finishTransfer}><h2>{transfer==='import'?'Импорт mRemoteNG':'Экспорт mRemoteNG'}</h2>
{#if file}<p class="filename">{file}</p>{/if}
<label class="clear-pass"><input type="checkbox" bind:checked={withSecrets}> {transfer==='import'?'Перенести сохранённые пароли':'Включить сохранённые пароли'}</label>
{#if transfer==='export'||(withSecrets&&needsKey)}<label>{transfer==='export'?'Задайте пароль XML-файла':'Пароль XML-файла mRemoteNG'}<input type="password" bind:value={key} required autocomplete="off"></label>{/if}
<div class="buttons"><button type="button" disabled={busy} on:click={()=>{transfer='';key=''}}>Отмена</button><button class="primary" disabled={busy}>{transfer==='import'?'Импортировать':'Экспортировать'}</button></div></form></div>{/if}
<Cloud revision={cloudRevision} visible={cloudOpen} editing={!!(form||remove||transfer||folderName!==null||iconFolder||draggedProfile||movingProfile)} on:state={e=>cloudState=e.detail} on:close={()=>cloudOpen=false} on:updated={async()=>{try{await reload();if(group&&!groups.some(f=>f.ID===group))group=null}catch(e){error=String(e)}}}/>
<Help section={helpSection} on:section={e=>helpSection=e.detail} on:close={()=>helpSection=''}/>
{#if error}<div class="error" role="alert">{error}<button on:click={()=>error=''}>×</button></div>{/if}



<style>
.help-nav{margin-left:auto;flex-shrink:0}
[draggable="true"]{cursor:grab}.branch .folder.drop-target{background:#214850;box-shadow:inset 0 0 0 2px #71dfc6}
.brand-icon{display:block;flex:none;margin-right:10px;object-fit:contain}
.branch{display:flex;align-items:center;min-width:0}.branch .twisty,.spacer{flex:0 0 20px;text-align:center;padding:4px 0}.folder,.leaf{white-space:nowrap;overflow:hidden;text-overflow:ellipsis}.folder{flex:1;min-width:0;padding:5px}.leaf{font-size:12px;padding:4px 8px;border-left:1px solid #416269;border-radius:0;color:#c0d8d8}aside>button,aside>.branch{flex-shrink:0}
.branch .folder,.leaf{display:flex;align-items:center;gap:7px}.folder span{overflow:hidden;text-overflow:ellipsis}.paint{opacity:0;padding:4px 6px}.branch:hover .paint,.branch:focus-within .paint{opacity:1}.tools{display:flex;flex-wrap:wrap;gap:6px;justify-content:flex-end}.notice{background:#e2f4ee;padding:12px;border-radius:8px}.filename{overflow-wrap:anywhere;color:#536976}aside{width:242px}
</style>


