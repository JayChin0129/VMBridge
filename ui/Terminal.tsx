import { useEffect, useRef } from "react";
import { Terminal } from "@xterm/xterm";
import { FitAddon } from "@xterm/addon-fit";
import "@xterm/xterm/css/xterm.css";
import { api } from "./state";
export default function Console({ id }: { id: string }) {
  const ref = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (!id) return;
    const term = new Terminal({
      fontSize: 13,
      fontFamily: "Cascadia Mono,Consolas,monospace",
      theme: { background: "#121918" },
      scrollback: 1500,
    });
    const fit = new FitAddon();
    term.loadAddon(fit);
    term.open(ref.current!);
    let chain = Promise.resolve();
    term.onData((data) => {
      chain = chain.then(() => api().Input(id, data)).catch(() => {});
    });
    const off = window.runtime.EventsOn("pty", (source, b) => {
      if (source === id)
        term.write(Uint8Array.from(atob(b), (x) => x.charCodeAt(0)));
    });
    const obs = new ResizeObserver(() => {
      if (ref.current?.offsetWidth) {
        fit.fit();
        api()
          .Terminal(id, term.cols, term.rows)
          .catch((e) => term.writeln(String(e)));
        term.focus();
      }
    });
    obs.observe(ref.current!);
    return () => {
      off();
      obs.disconnect();
      term.dispose();
    };
  }, [id]);
  return <div className="term" ref={ref} />;
}
