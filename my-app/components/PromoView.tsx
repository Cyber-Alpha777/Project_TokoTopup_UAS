"use client";

import Link from "next/link";
import DealCard from "@/components/DealCard";
import { useDeals } from "@/lib/catalog";
import { idr } from "@/lib/games";
import { api } from "@/lib/api";
import { useSession } from "@/lib/session";
import { useFetch } from "@/lib/useFetch";

const steps = [
  { t: "Top up sebagai member", d: "Masuk lalu top up game favoritmu. Top up memerlukan akun Member." },
  { t: "Selesaikan misi", d: "Setiap pesanan yang berstatus Berhasil menambah progres misi. Misi selesai memberi poin." },
  { t: "Tukar voucher", d: "Tukar poin di halaman Voucher, lalu pakai saat top up berikutnya." },
];

export default function PromoView() {
  const deals = useDeals();
  const { user } = useSession();
  const isMember = user?.role === "member";
  const offers = useFetch("promo-offers", () => api.rewards.offers(), isMember);

  return (
    <div className="space-y-14">
      <section className="rounded-2xl bg-linear-to-br from-purple-600 to-indigo-600 px-8 py-10 text-white">
        <h1 className="text-3xl font-extrabold">Promo &amp; Reward</h1>
        <p className="mt-2 max-w-xl text-indigo-100">Harga spesial, selesaikan misi untuk dapat poin, dan tukar dengan voucher diskon.</p>
      </section>

      <section>
        <h2 className="mb-5 text-2xl font-bold">Tawaran Spesial ％</h2>
        {deals.length === 0 ? <p className="text-sm text-gray-500">Belum ada tawaran spesial saat ini.</p> : (
          <div className="grid gap-4 md:grid-cols-2">
            {deals.map((d) => <DealCard key={d.game.id + d.item.id} game={d.game} item={d.item} />)}
          </div>
        )}
      </section>

      <section>
        <h2 className="mb-5 text-2xl font-bold">Cara dapat voucher</h2>
        <ol className="grid gap-4 md:grid-cols-3">
          {steps.map((s, i) => (
            <li key={s.t} className="rounded-xl bg-gray-50 p-5 dark:bg-gray-800">
              <span className="flex h-8 w-8 items-center justify-center rounded-full bg-indigo-600 text-sm font-bold text-white">{i + 1}</span>
              <h3 className="mt-3 font-semibold">{s.t}</h3>
              <p className="mt-1 text-sm text-gray-600 dark:text-gray-400">{s.d}</p>
            </li>
          ))}
        </ol>
      </section>

      <section>
        <div className="mb-5 flex items-center justify-between">
          <h2 className="text-2xl font-bold">Voucher yang bisa ditukar</h2>
          <Link href="/voucher" className="text-sm font-semibold text-indigo-600 hover:underline">Tukar sekarang ›</Link>
        </div>
        {!isMember ? (
          <p className="text-sm text-gray-500">Daftar voucher tampil untuk Member. <Link href="/login" className="font-semibold text-indigo-600">Masuk ›</Link></p>
        ) : (
          <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
            {(offers.data ?? []).map((o) => (
              <div key={o.id} className="vs-card p-4">
                <p className="font-bold">{o.label}</p>
                <p className="text-xs text-gray-500">Min. top up {idr(o.min_amount)}</p>
                <p className="text-xs text-gray-500">{o.percent > 0 ? `Diskon ${o.percent}% (maks. ${idr(o.max_discount)})` : `Potongan ${idr(o.value)}`}</p>
                <p className="mt-2 text-sm font-bold text-indigo-600">{o.cost} Pt</p>
              </div>
            ))}
          </div>
        )}
      </section>
    </div>
  );
}