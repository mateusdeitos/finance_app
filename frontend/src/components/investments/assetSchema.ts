import { z } from 'zod'
import { Investments } from '@/types/investments'
import { ASSET_TYPE_LABELS } from '@/utils/investments'

const assetTypes = Object.keys(ASSET_TYPE_LABELS) as [Investments.AssetType, ...Investments.AssetType[]]

/** Shared Zod schema for one asset (ativo) in every investment form. */
export const assetSchema = z.object({
  name: z.string().trim().min(1, 'Informe o ativo'),
  asset_type: z.enum(assetTypes, { message: 'Selecione o tipo' }),
  broker: z.string().optional(),
  current_balance: z.number().int().min(0, 'O saldo não pode ser negativo'),
  quantity: z.number().min(0, 'A quantidade não pode ser negativa'),
})

export type AssetFormValues = z.infer<typeof assetSchema>

/** Default values; asset_type starts empty so the user must pick one. */
export function emptyAsset(): AssetFormValues {
  return { name: '', asset_type: '' as Investments.AssetType, broker: '', current_balance: 0, quantity: 0 }
}

export function assetFromModel(asset: Investments.Asset): AssetFormValues {
  return {
    name: asset.name,
    asset_type: asset.asset_type,
    broker: asset.broker ?? '',
    current_balance: asset.initial_balance,
    quantity: asset.initial_quantity,
  }
}

export function toAssetInput(values: AssetFormValues): Investments.AssetInput {
  return {
    name: values.name.trim(),
    asset_type: values.asset_type,
    broker: values.broker?.trim() || undefined,
    current_balance: values.current_balance,
    quantity: values.quantity,
  }
}

/** Form shape for forms holding a list of assets (create/convert account). */
export const assetListSchema = z.object({
  assets: z.array(assetSchema).min(1, 'Informe ao menos um ativo'),
})

/** Form shape for converting an existing account into an investment account. */
export const convertSchema = assetListSchema.extend({
  adjust_balance: z.boolean(),
})

export type ConvertFormValues = z.infer<typeof convertSchema>
