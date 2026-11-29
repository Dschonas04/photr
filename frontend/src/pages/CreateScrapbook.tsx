import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { scrapbooks as api } from '../api/client';

const COLORS = ['#1b6ec2', '#2ea043', '#8250df', '#bf5b04', '#cf222e', '#57606a', '#d4a72c'];



export default function CreateScrapbook() {
  const navigate = useNavigate();
  const [form, setForm] = useState({ title: '', description: '', cover_color: COLORS[0], is_public: false });
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setLoading(true);
    setError('');
    try {
      const sb = await api.create(form);
      navigate(`/scrapbooks/${sb.id}`);
    } catch {
      setError('Die Sammlung konnte nicht angelegt werden.');
    } finally {
      setLoading(false);
    }
  }

  return (
    <main className="schmal">
      <h1>Neue Sammlung</h1>
      <div className="karte">
        {error && <div className="fehler" role="alert">{error}</div>}
        <form onSubmit={handleSubmit}>
          <label>Titel</label>
          <input required value={form.title}
            onChange={(e) => setForm({ ...form, title: e.target.value })} />
          <label>Beschreibung</label>
          <textarea value={form.description}
            onChange={(e) => setForm({ ...form, description: e.target.value })} />
          <label>Cover-Farbe</label>
          <div className="farben">
            {COLORS.map((c) => (
              <button key={c} type="button" className={form.cover_color === c ? 'aktiv' : ''} style={{ background: c }} aria-label={`Farbe ${c}`}
                onClick={() => setForm({ ...form, cover_color: c })} />
            ))}
          </div>
          <div className="haken">
            <input type="checkbox" id="public" checked={form.is_public}
              onChange={(e) => setForm({ ...form, is_public: e.target.checked })} />
            <label htmlFor="public">Öffentlich sichtbar</label>
          </div>
          <button className="primaer" style={{ marginTop: 18 }} disabled={loading}>
            {loading ? 'Wird angelegt …' : 'Sammlung anlegen'}
          </button>
        </form>
      </div>
    </main>
  );
}
