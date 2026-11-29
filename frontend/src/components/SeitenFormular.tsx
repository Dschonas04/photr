import { useState } from 'react';
import type { SeitenEingabe } from '../types';
import BildFeld from './BildFeld';

export default function SeitenFormular({ start, knopf, speichern, abbrechen }: {
  start: SeitenEingabe;
  knopf: string;
  speichern: (d: SeitenEingabe) => Promise<boolean>;
  abbrechen?: () => void;
}) {
  const [form, setForm] = useState(start);
  const [laeuft, setLaeuft] = useState(false);

  async function absenden(e: React.FormEvent) {
    e.preventDefault();
    setLaeuft(true);
    try {
      if (await speichern({ ...form, title: form.title.trim() }) && !abbrechen) setForm({ title: '', content: '', image_url: '' });
    } finally {
      setLaeuft(false);
    }
  }

  return (
    <form onSubmit={absenden} className="seitenformular">
      <label>Bild</label>
      <BildFeld wert={form.image_url} aendern={(image_url) => setForm((f) => ({ ...f, image_url }))} />
      <label>Titel</label>
      <input type="text" required maxLength={200} value={form.title} onChange={(e) => setForm({ ...form, title: e.target.value })} />
      <label>Text</label>
      <textarea maxLength={20000} value={form.content} onChange={(e) => setForm({ ...form, content: e.target.value })} />
      <div className="knopfreihe">
        <button className="primaer" disabled={laeuft || !form.title.trim()}>{laeuft ? 'Wird gespeichert …' : knopf}</button>
        {abbrechen && <button type="button" onClick={abbrechen}>Abbrechen</button>}
      </div>
    </form>
  );
}
