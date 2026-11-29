import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { scrapbooks as api } from '../api/client';
import type { Scrapbook } from '../types';
import ScrapbookCard from '../components/ScrapbookCard';

export default function Dashboard() {
  const [books, setBooks] = useState<Scrapbook[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    api.list()
      .then(setBooks)
      .catch(() => setBooks([]))
      .finally(() => setLoading(false));
  }, []);

  async function handleDelete(id: number) {
    if (!confirm('Sammlung wirklich löschen?')) return;
    await api.delete(id);
    setBooks((prev) => prev.filter((b) => b.id !== id));
  }

  return (
    <main>
      <div className="leiste">
        <h1>Meine Sammlungen</h1>
        <Link to="/scrapbooks/new" className="knopf primaer">Neue Sammlung</Link>
      </div>
      {loading ? (
        <p className="muted">Lädt …</p>
      ) : books.length === 0 ? (
        <div className="leer">
          <strong>Noch keine Sammlungen</strong>
          Leg die erste an, Seiten kommen danach dazu.
          <div><Link to="/scrapbooks/new" className="knopf primaer">Neue Sammlung</Link></div>
        </div>
      ) : (
        <div className="sammlungen">
          {books.map((b) => (
            <ScrapbookCard key={b.id} scrapbook={b} onDelete={handleDelete} />
          ))}
        </div>
      )}
    </main>
  );
}
