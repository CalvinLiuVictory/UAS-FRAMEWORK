// Nilai konstanta B5. Dasar dan tingkat kepastian ada di B5_Synchronizations.md.
export const SERVICE_FEE_IDR = 1250;
export const MEETING_POINT_FEE_IDR = 0;
export const ADDRESS_FEE_IDR = 10000; // perkiraan
export const SMALL_SELLER_MAX_ORDERS = 50; // asumsi tim

export type HandoverType = "MEETING_POINT" | "ADDRESS";

export function feeFor(handoverType: HandoverType): number {
  return handoverType === "MEETING_POINT" ? MEETING_POINT_FEE_IDR : ADDRESS_FEE_IDR;
}

export function isSmallSeller(completedOrders: number): boolean {
  return completedOrders < SMALL_SELLER_MAX_ORDERS;
}
