import { useRef, useState } from 'react';
import { Symbol } from './Symbol';
import { bilder, meldung } from '../api/client';

// Bild hochladen (auswählen, hineinziehen, einfügen) oder eine https-Adresse angeben.
export default function BildFeld({ wert, aendern }: { wert: string; aendern: (url: string) => void }) {
  const eingabe = useRef<HTMLInputElement>(null);
  const [laedt, setLaedt] = useState(false);
  const [ueber, setUeber] = useState(false);
  const [fehler, setFehler] = useState('');
  const [adresse, setAdresse] = useState(false);

  async function hochladen(datei: File | undefined) {
    if (!datei) return;
    if (!datei.type.startsWith('image/')) { setFehler('Das ist kein Bild.'); return; }
    setLaedt(true); setFehler('');
    try {
      aendern((await bilder.hochladen(datei)).url);
    } catch (e) {
      setFehler(meldung(e));
    } finally {
      setLaedt(false);
    }
  }

  if (wert) {
    return (
      <div className="bildfeld voll">
        <img src={wert} alt="" />
        <div className="knopfgruppe">
          <button type="button" className="klein" onClick={() => eingabe.current?.click()} disabled={laedt}>Ersetzen</button>
          <button type="button" className="klein leise gefahr" onClick={() => aendern('')}>Entfernen</button>
        </div>
        <input ref={eingabe} type="file" accept="image/jpeg,image/png,image/gif,image/webp" hidden onChange={(e) => hochladen(e.target.files?.[0])} />
      </div>
    );
  }

  return (
    <div>
      <div
        className={`bildfeld${ueber ? ' ueber' : ''}`}
        tabIndex={0}
        role="button"
        onClick={() => eingabe.current?.click()}
        onKeyDown={(e) => (e.key === 'Enter' || e.key === ' ') && (e.preventDefault(), eingabe.current?.click())}
        onDragOver={(e) => { e.preventDefault(); setUeber(true); }}
        onDragLeave={() => setUeber(false)}
        onDrop={(e) => { e.preventDefault(); setUeber(false); hochladen(e.dataTransfer.files[0]); }}
        onPaste={(e) => hochladen(e.clipboardData.files[0])}
      >
        {laedt ? 'Wird hochgeladen …' : <><Symbol name="images" /><strong>Bild hierher ziehen</strong> oder klicken zum Auswählen<span className="klein muted">JPEG, PNG, GIF oder WebP</span></>}
      </div>
      <input ref={eingabe} type="file" accept="image/jpeg,image/png,image/gif,image/webp" hidden onChange={(e) => hochladen(e.target.files?.[0])} />
      {fehler && <div className="feldfehler" role="alert">{fehler}</div>}
      {adresse ? (
        <input style={{ marginTop: 8 }} type="url" aria-label="Bildadresse" placeholder="https://…" autoFocus
          onKeyDown={(e) => { if (e.key === 'Enter') { e.preventDefault(); const v = e.currentTarget.value.trim(); if (v.startsWith('https://')) aendern(v); else setFehler('Bitte eine Adresse mit https:// angeben.'); } }}
          onBlur={(e) => { const v = e.currentTarget.value.trim(); if (v.startsWith('https://')) aendern(v); }} />
      ) : (
        <button type="button" className="textknopf" onClick={() => setAdresse(true)}>Stattdessen eine Bildadresse angeben</button>
      )}
    </div>
  );
}
