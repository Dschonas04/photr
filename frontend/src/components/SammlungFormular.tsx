import { useState } from 'react';
import type { SammlungEingabe } from '../types';

export const FARBEN = ['#000000', '#1b6ec2', '#2ea043', '#8250df', '#bf5b04', '#cf222e', '#57606a', '#d4a72c'];

export default function SammlungFormular({ start, knopf, speichern, abbrechen }: {
  start: SammlungEingabe;
  knopf: string;
  speichern: (d: SammlungEingabe) => Promise<void>;
  abbrechen?: () => void;
}) {
  const [form, setForm] = useState(start);
  const [laeuft, setLaeuft] = useState(false);

  async function absenden(e: React.FormEvent) {
    e.preventDefault();
    setLaeuft(true);
    try { await speichern({ ...form, title: form.title.trim(), description: form.description.trim() }); } finally { setLaeuft(false); }
  }

  return (
    <form onSubmit={absenden} className="formular">
      <label htmlFor="titel">Titel</label>
      <input id="titel" type="text" required maxLength={200} autoFocus value={form.title} onChange={(e) => setForm({ ...form, title: e.target.value })} />
      <label htmlFor="beschreibung">Beschreibung</label>
      <textarea id="beschreibung" maxLength={5000} value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} />
      <label>Farbe</label>
      <div className="farben" role="radiogroup" aria-label="Farbe">
        {FARBEN.map((c) => (
          <button key={c} type="button" role="radio" aria-checked={form.cover_color === c} aria-label={`Farbe ${c}`}
            className={form.cover_color === c ? 'aktiv' : ''} style={{ background: c }} onClick={() => setForm({ ...form, cover_color: c })} />
        ))}
      </div>
      <label className="schalter">
        <input type="checkbox" role="switch" checked={form.is_public} onChange={(e) => setForm({ ...form, is_public: e.target.checked })} /> Öffentlich
      </label>
      <p className="feld-hilfe">Jeder kann die Sammlung ohne Anmeldung ansehen.</p>
      <div className="knopfgruppe">
        <button className="primaer" disabled={laeuft || !form.title.trim()}>{laeuft ? 'Wird gespeichert …' : knopf}</button>
        {abbrechen && <button type="button" className="leise" onClick={abbrechen}>Abbrechen</button>}
      </div>
    </form>
  );
}
