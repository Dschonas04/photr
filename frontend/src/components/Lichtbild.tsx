import { useEffect } from 'react';
import type { Page } from '../types';
import { Symbol } from './Symbol';

// Großansicht eines Bildes; Pfeiltasten blättern durch die Seiten mit Bild.
export default function Lichtbild({ seiten, index, setzen }: { seiten: Page[]; index: number; setzen: (i: number | null) => void }) {
  const s = seiten[index];
  useEffect(() => {
    const taste = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setzen(null);
      if (e.key === 'ArrowRight' && index < seiten.length - 1) setzen(index + 1);
      if (e.key === 'ArrowLeft' && index > 0) setzen(index - 1);
    };
    window.addEventListener('keydown', taste);
    return () => window.removeEventListener('keydown', taste);
  }, [index, seiten.length, setzen]);
  if (!s) return null;
  return (
    <div className="lichtbild" role="dialog" aria-modal="true" aria-label={s.title} onClick={() => setzen(null)}>
      <figure onClick={(e) => e.stopPropagation()}>
        <img src={s.image_url} alt={s.title} />
        <figcaption>{s.title}<span>{index + 1} / {seiten.length}</span></figcaption>
      </figure>
      {index > 0 && <button type="button" className="blaettern links" aria-label="Vorheriges Bild" onClick={(e) => { e.stopPropagation(); setzen(index - 1); }}><Symbol name="chevron-left" /></button>}
      {index < seiten.length - 1 && <button type="button" className="blaettern rechts" aria-label="Nächstes Bild" onClick={(e) => { e.stopPropagation(); setzen(index + 1); }}><Symbol name="chevron-right" /></button>}
      <button type="button" className="schliessen" aria-label="Schließen" onClick={() => setzen(null)}><Symbol name="x" /></button>
    </div>
  );
}
