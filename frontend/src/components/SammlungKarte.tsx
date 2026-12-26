import { Link } from 'react-router-dom';
import { Symbol } from './Symbol';
import type { Scrapbook } from '../types';

const datum = (s: string) => new Date(s).toLocaleDateString('de-DE', { day: 'numeric', month: 'short', year: 'numeric' });

export default function SammlungKarte({ s, besitzerZeigen }: { s: Scrapbook; besitzerZeigen?: boolean }) {
  return (
    <Link to={`/sammlung/${s.id}`} className="sammlung">
      <div className="titelbild">
        {s.cover_image ? <img src={s.cover_image} alt="" loading="lazy" /> : <Symbol name="images" />}
      </div>
      <div className="text">
        <strong><span className="farbe-zeichen" style={{ background: s.cover_color }} />{s.title}</strong>
        {s.description && <p>{s.description}</p>}
        <span className="labels">
          <span>{s.page_count === 1 ? '1 Seite' : `${s.page_count} Seiten`}</span>
          <span>{besitzerZeigen ? s.owner : datum(s.updated_at)}</span>
          {!besitzerZeigen && <span className="pille">{s.is_public ? 'Öffentlich' : 'Privat'}</span>}
        </span>
      </div>
    </Link>
  );
}

// Platzhalter, solange die Liste lädt.
export const SammlungenLaden = () => (
  <div className="sammlungen" aria-busy="true">
    {[0, 1, 2].map((i) => (
      <div key={i} className="sammlung platzhalter">
        <div className="titelbild" />
        <div className="text"><span className="skelett" style={{ width: '55%' }} /><span className="skelett" style={{ width: '80%' }} /></div>
      </div>
    ))}
  </div>
);
