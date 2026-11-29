import { Link } from 'react-router-dom';
import type { Scrapbook } from '../types';

const datum = (s: string) => new Date(s).toLocaleDateString('de-DE', { day: 'numeric', month: 'short', year: 'numeric' });

export default function SammlungKarte({ s, besitzerZeigen }: { s: Scrapbook; besitzerZeigen?: boolean }) {
  return (
    <Link to={`/sammlung/${s.id}`} className="sammlung">
      <div className="titelbild" style={{ background: s.cover_color }}>
        {s.cover_image && <img src={s.cover_image} alt="" loading="lazy" />}
      </div>
      <div className="text">
        <strong>{s.title}</strong>
        {s.description && <p>{s.description}</p>}
        <span className="zeile klein muted">
          {s.page_count === 1 ? '1 Seite' : `${s.page_count} Seiten`}
          {besitzerZeigen ? ` · ${s.owner}` : ` · ${datum(s.updated_at)}`}
          {!besitzerZeigen && <span className={s.is_public ? 'pille info' : 'pille'}>{s.is_public ? 'Öffentlich' : 'Privat'}</span>}
        </span>
      </div>
    </Link>
  );
}
