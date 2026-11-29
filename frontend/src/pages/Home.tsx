import { useEffect, useState } from 'react';
import { scrapbooks as api } from '../api/client';
import type { Scrapbook } from '../types';
import ScrapbookCard from '../components/ScrapbookCard';

export default function Home() {
  const [books, setBooks] = useState<Scrapbook[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    api.listPublic()
      .then(setBooks)
      .catch(() => setBooks([]))
      .finally(() => setLoading(false));
  }, []);

  return (
    <main>
      <h1>Entdecken</h1>
      <p className="muted" style={{ marginTop: -10, marginBottom: 22 }}>Öffentliche Sammlungen: anlegen, gestalten und teilen.</p>
      {loading ? (
        <p className="muted">Lädt …</p>
      ) : books.length === 0 ? (
        <div className="leer"><strong>Noch nichts zu sehen</strong>Es gibt noch keine öffentlichen Sammlungen.</div>
      ) : (
        <div className="sammlungen">
          {books.map((b) => <ScrapbookCard key={b.id} scrapbook={b} />)}
        </div>
      )}
    </main>
  );
}
