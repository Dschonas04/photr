import { useId, useState } from 'react';
import type { SeitenEingabe } from '../types';
import BildFeld from './BildFeld';

export default function SeitenFormular({ start, knopf, speichern, abbrechen, zurueckhaltend }: {
  start: SeitenEingabe;
  knopf: string;
  speichern: (d: SeitenEingabe) => Promise<boolean>;
  abbrechen?: () => void;
  /** Kein schwarzer Knopf, weil gerade ein anderes Formular offen ist. */
  zurueckhaltend?: boolean;
}) {
  const id = useId();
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
    <form onSubmit={absenden} className="formular">
      <label>Bild</label>
      <BildFeld wert={form.image_url} aendern={(image_url) => setForm((f) => ({ ...f, image_url }))} />
      <label htmlFor={`${id}-titel`}>Titel</label>
      <input id={`${id}-titel`} type="text" required maxLength={200} value={form.title} onChange={(e) => setForm({ ...form, title: e.target.value })} />
      <label htmlFor={`${id}-text`}>Text</label>
      <textarea id={`${id}-text`} maxLength={20000} value={form.content} onChange={(e) => setForm({ ...form, content: e.target.value })} />
      <div className="knopfgruppe">
        <button className={zurueckhaltend ? undefined : 'primaer'} disabled={laeuft || !form.title.trim()}>{laeuft ? 'Wird gespeichert …' : knopf}</button>
        {abbrechen && <button type="button" className="leise" onClick={abbrechen}>Abbrechen</button>}
      </div>
    </form>
  );
}
