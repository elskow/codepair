const protocol = window.location.protocol === "https:" ? "wss:" : "ws:";

export const wsBase =
	import.meta.env.VITE_WS_URL || `${protocol}//${window.location.host}/ws`;
