// Pone el tema antes de pintar, para que el modo oscuro no parpadee en claro.
try { document.documentElement.dataset.theme = localStorage.getItem('ct4-tema') || 'light' } catch { document.documentElement.dataset.theme = 'light' }
