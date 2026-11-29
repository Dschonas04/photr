import { useEffect } from 'react';

export function useTitel(titel: string) {
  useEffect(() => {
    document.title = titel ? `${titel} · Photr` : 'Photr';
  }, [titel]);
}
