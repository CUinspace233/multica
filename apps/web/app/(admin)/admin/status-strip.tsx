// Enterprise fork (CUinspace233/multica): thin status strip rendered above
// the admin tabs. Surfaces instance identity + the numbers an operator
// scans for ("is the system healthy?") before they touch anything.
//
// Numbers read like `instance · uptime · signup · allowlist · runtimes · last
// admin action`. `ml-auto` pushes the last item right so the strip reads
// as a control-panel header instead of a footer.
//
// A client component so its labels go through useT(): the repo has no
// server-side translation API, and lint rejects hardcoded JSX text. It reads
// /api/admin/instance through the shared API client under the
// ["admin", "instance"] query key, which the Access tab invalidates so the
// allowlist counts follow its edits.
"use client";

import { useQuery } from "@tanstack/react-query";
import { useT } from "@multica/views/i18n";
import { getInstanceStats } from "@/lib/api/admin";

const INSTANCE_QUERY_KEY = ["admin", "instance"] as const;

function formatUptime(seconds: number): string {
  if (seconds < 60) return `${Math.round(seconds)}s`;
  const days = Math.floor(seconds / 86400);
  const hours = Math.floor((seconds % 86400) / 3600);
  const minutes = Math.floor((seconds % 3600) / 60);
  if (days > 0) return `${days}d ${hours}h`;
  if (hours > 0) return `${hours}h ${minutes}m`;
  return `${minutes}m`;
}

export function StatusStrip() {
  const { t } = useT("admin");
  const { data: stats } = useQuery({
    queryKey: INSTANCE_QUERY_KEY,
    queryFn: () => getInstanceStats(),
  });

  // Failure mode: don't block the whole admin page. Until the request
  // settles (or if it fails) every value reads as an em dash, so the
  // operator sees the strip is present but has nothing to report.
  const instance = stats?.instance_name || t(($) => $.status.instance);

  return (
    <div className="border-b h-auto md:h-9 shrink-0 flex flex-wrap items-center gap-x-3 gap-y-1 md:flex-nowrap md:gap-6 px-4 text-caption text-muted-foreground">
      <span className="font-mono">
        <span className="text-muted-foreground">{t(($) => $.status.instance)}</span>{" "}
        <span className="text-foreground">{instance}</span>
      </span>
      <span className="font-mono">
        <span className="text-muted-foreground">{t(($) => $.status.uptime)}</span>{" "}
        <span className="text-foreground">
          {stats ? formatUptime(stats.uptime_seconds) : "—"}
        </span>
      </span>
      <span className="font-mono">
        <span className="text-muted-foreground">{t(($) => $.status.signup)}</span>{" "}
        <span className={stats?.signup_open ? "text-success" : "text-muted-foreground"}>
          {stats
            ? stats.signup_open
              ? t(($) => $.status.signup_open)
              : t(($) => $.status.signup_closed)
            : "—"}
        </span>
      </span>
      <span className="font-mono">
        <span className="text-muted-foreground">{t(($) => $.status.allowlist)}</span>{" "}
        <span className="text-foreground">
          {stats
            ? t(($) => $.status.allowlist_counts, {
                emails: stats.allowlist_emails_count,
                domains: stats.allowlist_domains_count,
              })
            : "—"}
        </span>
      </span>
      <span className="font-mono">
        <span className="text-muted-foreground">{t(($) => $.status.runtimes)}</span>{" "}
        <span className="text-foreground">
          {stats
            ? t(($) => $.status.runtimes_counts, {
                online: stats.runtimes_online,
                total: stats.runtimes_total,
              })
            : "—"}
        </span>
      </span>
      <span className="ml-auto font-mono">
        <span className="text-muted-foreground">{t(($) => $.status.last_action)}</span>{" "}
        <span className="text-muted-foreground">{t(($) => $.status.last_action_never)}</span>
      </span>
    </div>
  );
}
