import { createContext, useCallback, useContext, useEffect, useRef, useState, type ReactNode } from 'react';
import { Symbol } from './Symbol';

// Kurze Meldungen unten rechts und Rückfragen als eigenes Fenster statt
// window.confirm: gleich im Aussehen, mit Tastatur bedienbar.
type Art = 'gut' | 'fehler';
interface Meldung { id: number; text: string; art: Art }
interface Frage { text: string; knopf: string; gefahr: boolean; antwort: (ja: boolean) => void }

const Ctx = createContext<{
  melden: (text: string, art?: Art) => void;
  fragen: (text: string, knopf?: string, gefahr?: boolean) => Promise<boolean>;
}>({ melden: () => {}, fragen: async () => false });

export function MeldungsAnbieter({ children }: { children: ReactNode }) {
  const [meldungen, setMeldungen] = useState<Meldung[]>([]);
  const [frage, setFrage] = useState<Frage | null>(null);
  const zaehler = useRef(0);

  const melden = useCallback((text: string, art: Art = 'gut') => {
    const id = ++zaehler.current;
    setMeldungen((m) => [...m, { id, text, art }]);
    setTimeout(() => setMeldungen((m) => m.filter((x) => x.id !== id)), art === 'fehler' ? 6000 : 3000);
  }, []);

  const fragen = useCallback((text: string, knopf = 'Löschen', gefahr = true) =>
    new Promise<boolean>((antwort) => setFrage({ text, knopf, gefahr, antwort })), []);

  const beantworten = (ja: boolean) => { frage?.antwort(ja); setFrage(null); };

  return (
    <Ctx.Provider value={{ melden, fragen }}>
      {children}
      <div className="meldungen" role="status" aria-live="polite">
        {meldungen.map((m) => <div key={m.id} className={`meldung ${m.art}`}>{m.text}</div>)}
      </div>
      {frage && (
        <Fenster titel="Bist du sicher?" schliessen={() => beantworten(false)} schmal>
          <p style={{ marginTop: 0 }}>{frage.text}</p>
          <div className="knopfreihe rechts">
            <button type="button" onClick={() => beantworten(false)}>Abbrechen</button>
            <button type="button" className={frage.gefahr ? 'gefahr-voll' : 'primaer'} autoFocus onClick={() => beantworten(true)}>{frage.knopf}</button>
          </div>
        </Fenster>
      )}
    </Ctx.Provider>
  );
}

export const useMeldungen = () => useContext(Ctx);

export function Fenster({ titel, schliessen, children, schmal }: { titel: string; schliessen: () => void; children: ReactNode; schmal?: boolean }) {
  useEffect(() => {
    const taste = (e: KeyboardEvent) => e.key === 'Escape' && schliessen();
    window.addEventListener('keydown', taste);
    return () => window.removeEventListener('keydown', taste);
  }, [schliessen]);
  return (
    <div className="schleier" onMouseDown={(e) => e.target === e.currentTarget && schliessen()}>
      <div className={`fenster karte${schmal ? ' schmal' : ''}`} role="dialog" aria-modal="true" aria-label={titel}>
        <div className="fensterkopf">
          <h2>{titel}</h2>
          <button type="button" className="symbolknopf" onClick={schliessen} aria-label="Schließen"><Symbol name="x" /></button>
        </div>
        {children}
      </div>
    </div>
  );
}
