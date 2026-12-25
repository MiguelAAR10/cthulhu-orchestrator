// Va antes de pintar: así la página no parpadea con el tema equivocado.
'use strict';
try {
  const tema = localStorage.getItem('studio-tema');
  if (tema === 'claro' || tema === 'oscuro') document.documentElement.dataset.tema = tema;
} catch { /* sin almacenamiento manda el sistema */ }
