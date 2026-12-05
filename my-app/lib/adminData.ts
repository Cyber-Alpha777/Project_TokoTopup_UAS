import { api, type AdminOrder } from "./api";

export async function fetchAllOrders(cap = 10): Promise<AdminOrder[]> {
  const out: AdminOrder[] = [];
  for (let page = 1; page <= cap; page++) {
    const r = await api.admin.orders({ page, page_size: 50 });
    out.push(...r.data);
    if (r.data.length === 0 || out.length >= r.total) break;
  }
  return out;
}