import { Investments } from '@/types/investments'

export const ASSET_TYPE_LABELS: Record<Investments.AssetType, string> = {
  cdb: 'CDB',
  lci: 'LCI',
  lca: 'LCA',
  tesouro_direto: 'Tesouro Direto',
  acao: 'Ação',
  fii: 'Fundo imobiliário (FII)',
  etf: 'ETF',
  bdr: 'BDR',
  fundo: 'Fundo de investimento',
  debenture: 'Debênture',
  cri_cra: 'CRI / CRA',
  poupanca: 'Poupança',
  previdencia: 'Previdência',
  cripto: 'Criptomoeda',
  outro: 'Outro',
}

export const ASSET_TYPE_OPTIONS = (Object.keys(ASSET_TYPE_LABELS) as Investments.AssetType[]).map((value) => ({
  value,
  label: ASSET_TYPE_LABELS[value],
}))

/** Well-known brokers offered as suggestions; the field accepts free text. */
export const BROKER_SUGGESTIONS = [
  'XP Investimentos',
  'Rico',
  'Clear',
  'BTG Pactual',
  'NuInvest',
  'Nubank',
  'Banco Inter',
  'Itaú (Íon)',
  'Bradesco',
  'Ágora',
  'Banco do Brasil',
  'Santander',
  'Caixa',
  'C6 Bank',
  'Genial Investimentos',
  'Toro Investimentos',
  'Modal Mais',
  'Órama',
  'Warren',
  'Avenue',
  'Mercado Pago',
  'PicPay',
  'Binance',
  'Mercado Bitcoin',
]

export const MOVEMENT_KIND_LABELS: Record<Investments.MovementKind, string> = {
  contribution: 'Aporte',
  withdrawal: 'Resgate',
  appreciation: 'Valorização',
  depreciation: 'Desvalorização',
  dividend: 'Dividendos',
}

/** Movement kinds backed by a transfer: they need an origin/destination account and accept quantity. */
export function isTransferKind(kind: Investments.MovementKind): boolean {
  return kind === 'contribution' || kind === 'withdrawal'
}

/** Sign of the movement's effect on the account balance (dividends are cash, still +). */
export function movementSign(kind: Investments.MovementKind): 1 | -1 {
  return kind === 'withdrawal' || kind === 'depreciation' ? -1 : 1
}

const quantityFormatter = new Intl.NumberFormat('pt-BR', { maximumFractionDigits: 8 })

export function formatQuantity(quantity: number): string {
  return quantityFormatter.format(quantity)
}

/** Net result of an asset: appreciation − depreciation + dividends (cents). */
/**
 * Result of the asset (cents): position − invested principal + dividends.
 * Includes the return earned before registration when transfers made before
 * it were linked as contributions.
 */
export function assetNetResult(summary: Investments.AssetSummary): number {
  return summary.current_balance - summary.invested + summary.dividends
}

/** Principal invested in the asset: initial invested + contributions − withdrawals (cents). */
export function assetInvestedPrincipal(asset: Investments.Asset): number {
  return asset.summary ? asset.summary.invested : asset.initial_invested
}

/** Effect of a linkable transfer on the position: +amount (aporte) or −amount (resgate). */
export function signedTransferAmount(transfer: Pick<Investments.LinkableTransfer, 'kind' | 'amount'>): number {
  return transfer.kind === 'withdrawal' ? -transfer.amount : transfer.amount
}

const percentFormatter = new Intl.NumberFormat('pt-BR', {
  style: 'percent',
  minimumFractionDigits: 2,
  maximumFractionDigits: 2,
  signDisplay: 'exceptZero',
})

/** Return of the asset over its invested principal, or null when there is no principal. */
export function formatAssetReturn(asset: Investments.Asset): string | null {
  if (!asset.summary) return null
  const principal = assetInvestedPrincipal(asset)
  if (principal <= 0) return null
  return percentFormatter.format(assetNetResult(asset.summary) / principal)
}
