import { useEffect, useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { scrapbooks as sbApi, pages as pageApi } from '../api/client';
import type { Scrapbook, Page } from '../types';


export default function ViewScrapbook() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const [scrapbook, setScrapbook] = useState<Scrapbook | null>(null);
  const [pagesList, setPagesList] = useState<Page[]>([]);
  const [form, setForm] = useState({ title: '', content: '', image_url: '' });
  const [loading, setLoading] = useState(true);
  const [adding, setAdding] = useState(false);

  useEffect(() => {
    if (!id) return;
    const numId = parseInt(id, 10);
    Promise.all([sbApi.get(numId), pageApi.list(numId)])
      .then(([sb, pgs]) => { setScrapbook(sb); setPagesList(pgs); })
      .catch(() => navigate('/dashboard'))
      .finally(() => setLoading(false));
  }, [id, navigate]);

  async function handleAddPage(e: React.FormEvent) {
    e.preventDefault();
    if (!id) return;
    setAdding(true);
    try {
      const p = await pageApi.create(parseInt(id, 10), {
        ...form,
        page_order: pagesList.length,
      });
      setPagesList((prev) => [...prev, p]);
      setForm({ title: '', content: '', image_url: '' });
    } finally {
      setAdding(false);
    }
  }

  async function handleDeletePage(pageId: number) {
    if (!id || !confirm('Seite löschen?')) return;
    await pageApi.delete(parseInt(id, 10), pageId);
    setPagesList((prev) => prev.filter((p) => p.id !== pageId));
  }

  if (loading) return <main><p className="muted">Lädt …</p></main>;
  if (!scrapbook) return null;

  return (
    <main className="schmal">
      <div className="titelband" style={{ background: scrapbook.cover_color }} />
      <div className="leiste">
        <h1>{scrapbook.title}</h1>
        <span className={scrapbook.is_public ? 'pille info' : 'pille'}>{scrapbook.is_public ? 'Öffentlich' : 'Privat'}</span>
      </div>
      {scrapbook.description && <p className="muted" style={{ marginTop: -8 }}>{scrapbook.description}</p>}

      <h2>Seiten ({pagesList.length})</h2>
      {pagesList.length === 0 && (
        <div className="leer"><strong>Noch keine Seiten</strong>Füg unten die erste hinzu.</div>
      )}
      {pagesList.map((p) => (
        <div key={p.id} className="karte seite">
          <h2>{p.title}</h2>
          {p.content && <p>{p.content}</p>}
          {p.image_url && <img src={p.image_url} alt={p.title} />}
          <button type="button" className="klein gefahr loeschen" onClick={() => handleDeletePage(p.id)}>Löschen</button>
        </div>
      ))}

      <h2>Neue Seite</h2>
      <div className="karte">
        <form onSubmit={handleAddPage}>
          <label>Seitentitel</label>
          <input required value={form.title}
            onChange={(e) => setForm({ ...form, title: e.target.value })} />
          <label>Inhalt</label>
          <textarea value={form.content}
            onChange={(e) => setForm({ ...form, content: e.target.value })} />
          <label>Bild-Adresse (optional)</label>
          <input value={form.image_url} placeholder="https://…"
            onChange={(e) => setForm({ ...form, image_url: e.target.value })} />
          <button className="primaer" style={{ marginTop: 16 }} disabled={adding}>
            {adding ? 'Wird hinzugefügt …' : 'Seite hinzufügen'}
          </button>
        </form>
      </div>
    </main>
  );
}
