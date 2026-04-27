import { LinkItem, ColumnId } from '../types';
import { useLinkStore } from '../store/useLinkStore';

export const LinkCard = ({ link }: { link: LinkItem }) => {
  const { moveLink, removeLink } = useLinkStore();
  const columns: ColumnId[] = ['todo', 'reading', 'done'];
  return (
    <div className="p-4 mb-3 bg-white rounded-lg border border-slate-200 shadow-sm">
      <a href={link.url} target="_blank" className="block font-semibold text-blue-600 hover:underline mb-2">{link.title}</a>
      <div className="flex gap-2 mb-3">
        {link.tags.map(t => <span key={t} className="text-xs bg-slate-100 px-2 py-1 rounded text-slate-600">#{t}</span>)}
      </div>
      <div className="flex justify-between items-center">
        <select value={link.column} onChange={(e) => moveLink(link.id, e.target.value as ColumnId)} className="text-xs border rounded p-1">
          {columns.map(c => <option key={c} value={c}>{c.toUpperCase()}</option>)}
        </select>
        <button onClick={() => removeLink(link.id)} className="text-red-400 hover:text-red-600 text-xs">Delete</button>
      </div>
    </div>
  );
};