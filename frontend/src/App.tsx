import { BrowserRouter, Navigate, Route, Routes, useLocation } from 'react-router-dom';
import type { ReactNode } from 'react';
import './basis.css';
import './stil.css';
import Rahmen from './components/Rahmen';
import { MeldungsAnbieter } from './components/Meldungen';
import { KontoAnbieter, useKonto } from './konto';
import Entdecken from './pages/Entdecken';
import Meine from './pages/Meine';
import Neu from './pages/Neu';
import Sammlung from './pages/Sammlung';
import { Anmelden, Registrieren } from './pages/Anmelden';
import NichtGefunden from './pages/NichtGefunden';

function NurAngemeldet({ children }: { children: ReactNode }) {
  const { nutzer, bereit } = useKonto();
  const ort = useLocation();
  if (!bereit) return null;
  return nutzer ? <>{children}</> : <Navigate to="/anmelden" replace state={{ zurueck: ort.pathname }} />;
}

export default function App() {
  return (
    <BrowserRouter>
      <KontoAnbieter>
        <MeldungsAnbieter>
          <Routes>
            <Route element={<Rahmen />}>
              <Route path="/" element={<Entdecken />} />
              <Route path="/anmelden" element={<Anmelden />} />
              <Route path="/registrieren" element={<Registrieren />} />
              <Route path="/meine" element={<NurAngemeldet><Meine /></NurAngemeldet>} />
              <Route path="/neu" element={<NurAngemeldet><Neu /></NurAngemeldet>} />
              <Route path="/sammlung/:id" element={<Sammlung />} />
              {/* Alte Adressen aus 1.x */}
              <Route path="/dashboard" element={<Navigate to="/meine" replace />} />
              <Route path="/login" element={<Navigate to="/anmelden" replace />} />
              <Route path="/register" element={<Navigate to="/registrieren" replace />} />
              <Route path="/scrapbooks/new" element={<Navigate to="/neu" replace />} />
              <Route path="/scrapbooks/:id" element={<AlteSammlung />} />
              <Route path="*" element={<NichtGefunden />} />
            </Route>
          </Routes>
        </MeldungsAnbieter>
      </KontoAnbieter>
    </BrowserRouter>
  );
}

function AlteSammlung() {
  const id = useLocation().pathname.split('/').pop();
  return <Navigate to={`/sammlung/${id}`} replace />;
}
