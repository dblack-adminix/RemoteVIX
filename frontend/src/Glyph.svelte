<script context="module">
 const folderShape='M3 7a2 2 0 0 1 2-2h5l2 3h7a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z M3 10h18';
 export const folders={
 folder:['Обычная папка','#e9ad46',folderShape],
 'folder-blue':['Синяя папка','#66abef',folderShape],
 'folder-green':['Зелёная папка','#5abe91',folderShape],
 'folder-red':['Красная папка','#e57a75',folderShape],
 'folder-violet':['Фиолетовая папка','#b190db',folderShape],
 'folder-lock':['Закрытая папка','#6dbac3',folderShape+' M10 15h5v3h-5z M11 15v-1a1.5 1.5 0 0 1 3 0v1'],
 'folder-star':['Избранная папка','#edad54',folderShape+' M12 11.5l1 2 2.3.4-1.6 1.5.4 2.2-2.1-1.1-2 1.1.4-2.2-1.7-1.5 2.3-.4z'],
 'folder-code':['Папка разработки','#73b796',folderShape+' M10 13l-2 2 2 2 M14 13l2 2-2 2'],
 'folder-tools':['Системная папка','#9badbb',folderShape+' M9 15h6 M12 12v6']
 };
 export const sessions={
  router:['Маршрутизатор','#54b1ae','M3 14h18v6H3z M6 14V5 M18 14V5 M6 17h1 M10 17h1'],
  globe:['Веб-сервер','#54aad6','M12 2a10 10 0 1 0 0 20 10 10 0 1 0 0-20z M2 12h20 M12 2c-6 6-6 14 0 20 6-6 6-14 0-20z'],
  storage:['Хранилище','#b391ce','M5 5h14l3 10v5H2v-5z M2 15h20 M16 17.5h3'],
  laptop:['Ноутбук','#77a9d2','M5 4h14v12H5z M5 16l-3 4h20l-3-4'],
  windows:['Windows','#4f9ae3','M3 5l8-1v7H3z M14 3.5l7-1v8.5h-7z M3 14h8v6l-8-1z M14 14h7v8l-7-1.5z'],
  vpn:['VPN','#59bca1','M5 10h14v11H5z M8 10V7a4 4 0 0 1 8 0v3 M12 14v3'],
  mail:['Почта','#dd9963','M2 5h20v14H2z M2 5l10 8L22 5'],
  containers:['Контейнеры','#559dc8','M2 4h9v7H2z M13 4h9v7h-9z M7 13h10v7H7z'],
  chip:['Гипервизор','#bd8bcb','M6 6h12v12H6z M9 9h6v6H9z M9 2v4 M15 2v4 M9 18v4 M15 18v4 M2 9h4 M18 9h4 M2 15h4 M18 15h4'],
  monitor:['Мониторинг','#e3897c','M2 12h5l3-7 4 14 3-7h5'],
  backup:['Резервная копия','#91b87a','M3 11a9 9 0 1 1 2 7 M3 5v6h6 M12 7v5l4 2'],
  gateway:['Шлюз','#c9a268','M4 20V4h10v16z M9 12h1 M15 12h7 M19 9l3 3-3 3'],
  terminal:['Терминал','#35b89e','M4 4h16v16H4z M7 9l3 3-3 3 M12 16h5'],
  desktop:['Рабочий стол','#5c9ced','M3 4h18v13H3z M12 17v4 M8 21h8'],
  server:['Сервер','#9482e0','M4 4h16v6H4z M4 14h16v6H4z M7 7h1 M7 17h1'],
  vm:['Виртуальная машина','#d18651','M12 2l9 5v10l-9 5-9-5V7z M3 7l9 5 9-5 M12 12v10'],
  database:['База данных','#55a8ce','M4 6a8 3 0 1 0 16 0 8 3 0 1 0-16 0 M4 6v12a8 3 0 0 0 16 0V6 M4 12a8 3 0 0 0 16 0'],
  cloud:['Облако','#68afc6','M6 18a4.5 4.5 0 0 1-.7-9 6.5 6.5 0 0 1 12.5-1A5 5 0 0 1 18 18z'],
  shield:['Защита','#72ae78','M12 2l8 3v6c0 5-5 9-8 11-3-2-8-6-8-11V5z M8 11l3 3 5-6'],
  network:['Сеть','#ab87cc','M9 3h6v5H9z M12 8v4 M5 16v-4h14v4 M2 16h6v5H2z M16 16h6v5h-6z']
 };
</script>
<script>
 export let name='',fallback='folder',size=19,kind='';
 $: isFolder=kind==='folder'||(!kind&&fallback==='folder');
 $: item=isFolder?(folders[name] || (sessions[name]?[sessions[name][0],sessions[name][1],folderShape]:folders.folder)):(sessions[name]||sessions[fallback]||sessions.terminal);
</script>
<svg aria-hidden="true" width={size} height={size} viewBox="0 0 24 24" style={'color:'+item[1]}><path d={item[2]} fill="currentColor" fill-opacity=".15" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"/></svg>
<style>svg{flex-shrink:0;vertical-align:middle}</style>
