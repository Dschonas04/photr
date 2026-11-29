import type { Scrapbook } from '../types';
import { Link } from 'react-router-dom';

interface Props {
  scrapbook: Scrapbook;
  onDelete?: (id: number) => void;
}

export default function ScrapbookCard({ scrapbook, onDelete }: Props) {
  return (
    <Link to={`/scrapbooks/${scrapbook.id}`} className="sammlung">
      <div className="band" style={{ background: scrapbook.cover_color }} />
      <div className="text">
        <strong>{scrapbook.title}</strong>
        {scrapbook.description && <p>{scrapbook.description}</p>}
        <span><span className={scrapbook.is_public ? 'pille info' : 'pille'}>{scrapbook.is_public ? 'Öffentlich' : 'Privat'}</span></span>
      </div>
      {onDelete && (
        <button
          type="button"
          className="klein loeschen"
          title="Sammlung löschen"
          onClick={(e) => {
            e.preventDefault();
            onDelete(scrapbook.id);
          }}
        >
          Löschen
        </button>
      )}
    </Link>
  );
}
