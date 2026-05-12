import Socket from '@/lib/Socket';

const socket = new Socket(() => {
  const baseURI = `ws${document.baseURI.substr(4)}`;
  let url = `${baseURI}api/ws`;
  try {
    // Browsers cannot set Authorization on WS upgrade, so embed iframes pass the token via query.
    const token = window.sessionStorage.getItem('semaphore_embed_access_token');
    if (token) {
      const sep = url.includes('?') ? '&' : '?';
      url += `${sep}access_token=${encodeURIComponent(token)}`;
    }
  } catch (e) { /* sessionStorage may be unavailable */ }
  return new WebSocket(url);
});

export default socket;
