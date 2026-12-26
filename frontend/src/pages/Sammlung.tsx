import { useCallback, useEffect, useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { ApiFehler, meldung, pages as seitenApi, scrapbooks } from '../api/client';
import type { Page, Scrapbook } from '../types';
import { Fenster, useMeldungen } from '../components/Meldungen';
import SammlungFormular from '../components/SammlungFormular';
import SeitenFormular from '../components/SeitenFormular';
import { Symbol } from '../components/Symbol';
import Lichtbild from '../components/Lichtbild';
import NichtGefunden from './NichtGefunden';
import { useTitel } from '../hooks/titel';

const datum = (s: string) => new Date(s).toLocaleDateString('de-DE', { day: 'numeric', month: 'long', year: 'numeric' });

export default function Sammlung() {
  const id = Number(useParams().id);
  const navigate = useNavigate();
  const { melden, fragen } = useMeldungen();
  const [sammlung, setSammlung] = useState<Scrapbook | null>(null);
  const [seiten, setSeiten] = useState<Page[]>([]);
  const [zustand, setZustand] = useState<'laedt' | 'da' | 'fehlt' | 'fehler'>('laedt');
  const [fehler, setFehler] = useState('');
  const [bearbeiten, setBearbeiten] = useState(false);
  const [seiteInArbeit, setSeiteInArbeit] = useState<number | null>(null);
  const [gross, setGross] = useState<number | null>(null);
  useTitel(sammlung?.title || '');

  const laden = useCallback(() => {
    if (!Number.isInteger(id) || id < 1) { setZustand('fehlt'); return; }
    Promise.all([scrapbooks.get(id), seitenApi.list(id)])
      .then(([s, p]) => { setSammlung(s); setSeiten(p); setZustand('da'); })
      .catch((e) => {
        if (e instanceof ApiFehler && e.status === 404) setZustand('fehlt');
        else { setFehler(meldung(e)); setZustand('fehler'); }
      });
  }, [id]);
  useEffect(laden, [laden]);

  if (zustand === 'fehlt') return <NichtGefunden text="Diese Sammlung gibt es nicht, oder sie ist privat." />;
  if (zustand === 'fehler') return <main><div className="fehler" role="alert">{fehler} <button type="button" className="klein" onClick={laden}>Erneut versuchen</button></div></main>;
  if (!sammlung) return <main className="schmal"><span className="skelett titel" /><span className="skelett block" /></main>;

  const darf = !!sammlung.can_edit;
  const mitBild = seiten.filter((p) => p.image_url);

  async function sammlungLoeschen() {
    if (!(await fragen(`„${sammlung!.title}“ mit ${seiten.length === 1 ? 'einer Seite' : `${seiten.length} Seiten`} löschen? Das lässt sich nicht rückgängig machen.`))) return;
    try {
      await scrapbooks.delete(id);
      melden('Sammlung gelöscht.');
      navigate('/meine');
    } catch (e) { melden(meldung(e), 'fehler'); }
  }

  async function seiteLoeschen(p: Page) {
    if (!(await fragen(`Seite „${p.title}“ löschen?`))) return;
    try {
      await seitenApi.delete(id, p.id);
      setSeiten((l) => l.filter((x) => x.id !== p.id));
      melden('Seite gelöscht.');
    } catch (e) { melden(meldung(e), 'fehler'); }
  }

  async function verschieben(i: number, um: number) {
    const neu = [...seiten];
    const [p] = neu.splice(i, 1);
    neu.splice(i + um, 0, p);
    const vorher = seiten;
    setSeiten(neu);
    try { await scrapbooks.order(id, neu.map((x) => x.id)); } catch (e) { setSeiten(vorher); melden(meldung(e), 'fehler'); }
  }

  async function linkKopieren() {
    try { await navigator.clipboard.writeText(location.href); melden('Link kopiert.'); } catch { melden('Der Link ließ sich nicht kopieren.', 'fehler'); }
  }

  return (
    <main className="schmal">
      <div className="leiste">
        <h1><span className="farbe-zeichen" style={{ background: sammlung.cover_color }} />{sammlung.title}</h1>
        {darf && <>
          {sammlung.is_public && <button type="button" onClick={linkKopieren}>Link kopieren</button>}
          <button type="button" onClick={() => setBearbeiten(true)}>Bearbeiten</button>
          <button type="button" className="leise gefahr" onClick={sammlungLoeschen}>Löschen</button>
        </>}
        {!darf && sammlung.is_public && <button type="button" onClick={linkKopieren}>Link kopieren</button>}
      </div>
      <div className="labels metazeile">
        <span className="pille">{sammlung.is_public ? 'Öffentlich' : 'Privat'}</span>
        <span>von {sammlung.owner}</span>
        <span>{seiten.length === 1 ? '1 Seite' : `${seiten.length} Seiten`}</span>
        <span>geändert am {datum(sammlung.updated_at)}</span>
      </div>
      {sammlung.description && <p className="beschreibung">{sammlung.description}</p>}

      {seiten.length === 0 && (
        <div className="leer">
          <strong>Noch keine Seiten</strong>
          {darf ? 'Füg unten die erste Seite mit Bild und Text hinzu.' : 'In dieser Sammlung steht noch nichts.'}
        </div>
      )}

      {seiten.map((p, i) => (
        <article key={p.id} className="karte seite">
          {seiteInArbeit === p.id ? (
            <SeitenFormular
              start={{ title: p.title, content: p.content, image_url: p.image_url }}
              knopf="Speichern"
              abbrechen={() => setSeiteInArbeit(null)}
              speichern={async (d) => {
                try {
                  const neu = await seitenApi.update(id, p.id, d);
                  setSeiten((l) => l.map((x) => (x.id === p.id ? neu : x)));
                  setSeiteInArbeit(null);
                  melden('Seite gespeichert.');
                  return true;
                } catch (e) { melden(meldung(e), 'fehler'); return false; }
              }}
            />
          ) : (
            <>
              {p.image_url && (
                <button type="button" className="bildknopf" onClick={() => setGross(mitBild.indexOf(p))} aria-label={`${p.title} groß ansehen`}>
                  <img src={p.image_url} alt={p.title} loading="lazy" />
                </button>
              )}
              <div className="seitenkopf">
                <h2>{p.title}</h2>
                {darf && (
                  <div className="seitenwerkzeug">
                    <button type="button" className="klein leise nursymbol" disabled={i === 0} onClick={() => verschieben(i, -1)} aria-label="Nach oben" title="Nach oben"><Symbol name="chevron-up" /></button>
                    <button type="button" className="klein leise nursymbol" disabled={i === seiten.length - 1} onClick={() => verschieben(i, 1)} aria-label="Nach unten" title="Nach unten"><Symbol name="chevron-down" /></button>
                    <button type="button" className="klein leise" onClick={() => setSeiteInArbeit(p.id)}>Bearbeiten</button>
                    <button type="button" className="klein leise gefahr" onClick={() => seiteLoeschen(p)}>Löschen</button>
                  </div>
                )}
              </div>
              {p.content && <p className="seitentext">{p.content}</p>}
            </>
          )}
        </article>
      ))}

      {darf && (
        <>
          <h2>Neue Seite</h2>
          <div className="karte formularkarte">
            <SeitenFormular
              start={{ title: '', content: '', image_url: '' }}
              knopf="Seite hinzufügen"
              zurueckhaltend={seiteInArbeit !== null || bearbeiten}
              speichern={async (d) => {
                try {
                  const neu = await seitenApi.create(id, d);
                  setSeiten((l) => [...l, neu]);
                  melden('Seite hinzugefügt.');
                  return true;
                } catch (e) { melden(meldung(e), 'fehler'); return false; }
              }}
            />
          </div>
        </>
      )}

      {bearbeiten && (
        <Fenster titel="Sammlung bearbeiten" schliessen={() => setBearbeiten(false)}>
          <SammlungFormular
            start={{ title: sammlung.title, description: sammlung.description, cover_color: sammlung.cover_color, is_public: sammlung.is_public }}
            knopf="Speichern"
            abbrechen={() => setBearbeiten(false)}
            speichern={async (d) => {
              try {
                setSammlung(await scrapbooks.update(id, d));
                setBearbeiten(false);
                melden('Gespeichert.');
              } catch (e) { melden(meldung(e), 'fehler'); }
            }}
          />
        </Fenster>
      )}
      {gross !== null && <Lichtbild seiten={mitBild} index={gross} setzen={setGross} />}
    </main>
  );
}
