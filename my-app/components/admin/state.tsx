"use client";

import { btn } from "./ui";

export function Loading({ text = "Memuat..." }: { text?: string }) {
  return <p className="py-10 text-center text-gray-500">{text}</p>;
}

export function ErrorBox({ error, onRetry }: { error: Error; onRetry?: () => void }) {
  return (
    <div role="alert" className="vs-card p-10 text-center">
      <p className="font-bold">Data gagal dimuat</p>
      <p className="mt-1 text-sm text-gray-500">{error.message}</p>
      {onRetry && <button onClick={onRetry} className={`${btn.primary} mt-4`}>Coba lagi</button>}
    </div>
  );
}