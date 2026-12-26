import { useNavigate } from 'react-router-dom';
import { meldung, scrapbooks } from '../api/client';
import SammlungFormular, { FARBEN } from '../components/SammlungFormular';
import { useMeldungen } from '../components/Meldungen';
import { useTitel } from '../hooks/titel';

export default function Neu() {
  useTitel('Neue Sammlung');
  const navigate = useNavigate();
  const { melden } = useMeldungen();
  return (
    <main className="schmal">
      <h1>Neue Sammlung</h1>
      <div className="karte formularkarte">
        <SammlungFormular
          start={{ title: '', description: '', cover_color: FARBEN[0], is_public: false }}
          knopf="Sammlung anlegen"
          abbrechen={() => navigate(-1)}
          speichern={async (d) => {
            try {
              const s = await scrapbooks.create(d);
              melden('Sammlung angelegt. Jetzt die erste Seite hinzufügen.');
              navigate(`/sammlung/${s.id}`);
            } catch (e) {
              melden(meldung(e), 'fehler');
            }
          }}
        />
      </div>
    </main>
  );
}
