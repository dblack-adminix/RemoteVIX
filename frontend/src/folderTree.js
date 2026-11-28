export function flattenFolders(folders, collapsed) {
  const children = new Map();
  for (const folder of folders) {
    if (!children.has(folder.Parent)) children.set(folder.Parent, []);
    children.get(folder.Parent).push(folder);
  }
  const rows = [];
  function visit(parent, depth, prefix, visible) {
    for (const f of children.get(parent) || []) {
      const path = prefix ? prefix + ' › ' + f.Name : f.Name;
      rows.push({...f, depth, path, visible, hasChildren: children.has(f.ID)});
      visit(f.ID, depth + 1, path, visible && !collapsed.has(f.ID));
    }
  }
  visit('', 0, '', true);
  return rows;
}
