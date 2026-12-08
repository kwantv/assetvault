
import { Suspense, type ReactNode } from "react";
import Link from "next/link";
import { requireUser } from "@/lib/dal";
import { logoutAction } from "@/app/actions/auth";

async function DashboardShell({ children }: { children: ReactNode }) {
  const user = await requireUser();

  return (
    <div className="min-h-screen flex">
      <aside className="w-60 border-r p-6 flex flex-col gap-8">
        <Link href="/dashboard" className="text-xl font-semibold">
          AssetVault
        </Link>

        <nav className="flex flex-col gap-3">
          <Link href="/dashboard">Overview</Link>
          <Link href="/dashboard/assets">Assets</Link>
          <Link href="/dashboard/collections">Collections</Link>
          <Link href="/dashboard/settings">Settings</Link>
        </nav>

        <div className="mt-auto flex flex-col gap-3">
          <p className="text-sm text-muted-foreground">{user.email}</p>

          <form action={logoutAction}>
            <button type="submit">Sign out</button>
          </form>
        </div>
      </aside>

      <main className="flex-1 p-8">{children}</main>
    </div>
  );
}

export default function DashboardLayout({
  children,
}: {
  children: ReactNode;
}) {
  return (
    <Suspense fallback={<p className="p-8">Loading dashboard...</p>}>
      <DashboardShell>{children}</DashboardShell>
    </Suspense>
  );
}
