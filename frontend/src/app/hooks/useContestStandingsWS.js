import { useEffect, useRef, useState } from "react";
import api, {
  buildContestWebSocketURL,
  getAuthToken,
  mapBackendStandingRow,
} from "../services/api";

const INITIAL_RECONNECT_MS = 1000;
const MAX_RECONNECT_MS = 15000;

export function useContestStandingsWS({ contestId, enabled, onStandings }) {
  const [status, setStatus] = useState("idle"); // 'idle' | 'connecting' | 'connected' | 'reconnecting' | 'error'
  const [error, setError] = useState("");
  const onStandingsRef = useRef(onStandings);
  const lastSequenceRef = useRef(0);

  useEffect(() => {
    onStandingsRef.current = onStandings;
  }, [onStandings]);

  useEffect(() => {
    lastSequenceRef.current = 0;

    if (!enabled || !contestId || !getAuthToken() || typeof WebSocket === "undefined") {
      setStatus("idle");
      setError("");
      return undefined;
    }

    let disposed = false;
    let activeSocket = null;
    let activeController = null;
    let reconnectTimer = null;
    let attempt = 0;

    const cleanupSocket = () => {
      if (activeController) {
        activeController.abort();
        activeController = null;
      }
      if (activeSocket) {
        const sock = activeSocket;
        activeSocket = null;
        sock.onopen = null;
        sock.onmessage = null;
        sock.onerror = null;
        sock.onclose = null;
        if (sock.readyState === WebSocket.OPEN || sock.readyState === WebSocket.CONNECTING) {
          sock.close();
        }
      }
    };

    const scheduleReconnect = () => {
      if (disposed) return;
      const delay = Math.min(INITIAL_RECONNECT_MS * 2 ** attempt, MAX_RECONNECT_MS);
      attempt += 1;
      setStatus("reconnecting");
      reconnectTimer = setTimeout(() => {
        if (!disposed) {
          connect();
        }
      }, delay);
    };

    const connect = async () => {
      if (disposed) return;
      cleanupSocket();

      const controller = new AbortController();
      activeController = controller;
      setStatus(attempt > 0 ? "reconnecting" : "connecting");

      let ticket;
      try {
        const data = await api.getWebSocketTicket({ signal: controller.signal });
        ticket = data?.ticket;
        if (!ticket) {
          throw new Error("Missing WebSocket ticket from server");
        }
      } catch (err) {
        if (disposed || err?.name === "AbortError") return;
        if (err?.status === 401 || err?.status === 403) {
          setStatus("error");
          setError(err.message || "Not authorized for live contest updates.");
          return;
        }
        setError(err?.message || "Failed to obtain live connection ticket.");
        scheduleReconnect();
        return;
      }

      if (disposed) return;

      let ws;
      try {
        ws = new WebSocket(buildContestWebSocketURL(contestId, ticket));
      } catch (err) {
        setError(err?.message || "Failed to open live standings connection.");
        scheduleReconnect();
        return;
      }

      activeSocket = ws;

      ws.onopen = () => {
        if (disposed) {
          ws.close();
          return;
        }
        attempt = 0;
        setStatus("connected");
        setError("");
      };

      ws.onmessage = (event) => {
        if (disposed) return;
        try {
          const msg = JSON.parse(event.data);
          if (msg?.type !== "standings_snapshot" && msg?.type !== "standings_update") {
            return;
          }
          if (!Array.isArray(msg.standings)) {
            return;
          }
          const seq = typeof msg.sequence === "number" ? msg.sequence : 0;
          if (msg.type === "standings_update" && seq > 0 && seq <= lastSequenceRef.current) {
            return;
          }
          if (seq > 0) {
            lastSequenceRef.current = seq;
          }
          const mapped = msg.standings.map(mapBackendStandingRow);
          onStandingsRef.current?.(mapped, msg);
        } catch {
          // Ignore malformed non-JSON frames
        }
      };

      ws.onerror = () => {
        if (!disposed) {
          setError("Live standings connection interrupted.");
        }
      };

      ws.onclose = () => {
        if (disposed) return;
        if (activeSocket === ws) {
          activeSocket = null;
        }
        scheduleReconnect();
      };
    };

    connect();

    return () => {
      disposed = true;
      if (reconnectTimer) {
        clearTimeout(reconnectTimer);
        reconnectTimer = null;
      }
      cleanupSocket();
      setStatus("idle");
    };
  }, [contestId, enabled]);

  return { status, error };
}
