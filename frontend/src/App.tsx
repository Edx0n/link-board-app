import { useState } from 'react';
import { useLinkStore } from './store/useLinkStore';
import { LinkCard } from './components/LinkCard';

export default function App() {
  const { links, addLink } = useLinkStore();
  const [url, setUrl] = useState('');
  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!url) return;
    addLink(url, new URL(url).hostname, ['web']);
    setUrl('');
  };
  return (
    <div className="min-h-screen bg-slate-50 p-8">
      <header className="mb-8">
        <h1 className="text-3xl font-bold">Link Board</h1>
        <form onSubmit={handleSubmit} className="mt-4 flex gap-2">
          <input value={url} onChange={e => setUrl(e.target.value)} placeholder="Paste URL..." className="flex-1 p-2 border rounded" />
          <button className="bg-blue-600 text-white px-4 py-2 rounded">Add Link</button>
        </form>
      </header>
      <main className="grid grid-cols-3 gap-6">
        {['todo', 'reading', 'done'].map(col => (
          <div key={col} className="bg-slate-200 p-4 rounded-xl">
            <h2 className="font-bold mb-4 uppercase text-slate-500">{col}</h2>
            {links.filter(l => l.column === col).map(l => <LinkCard key={l.id} link={l} />)}
          </div>
        ))}
      </main>
    </div>
  );
}