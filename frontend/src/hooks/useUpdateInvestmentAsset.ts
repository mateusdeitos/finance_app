import { useMutation } from '@tanstack/react-query'
import { updateInvestmentAsset } from '@/api/investments'
import { Investments } from '@/types/investments'

interface Options {
  onSuccess?: () => void
}

export function useUpdateInvestmentAsset({ onSuccess }: Options = {}) {
  const mutation = useMutation({
    mutationFn: ({ assetId, payload }: { assetId: number; payload: Investments.AssetInput }) =>
      updateInvestmentAsset(assetId, payload),
    onSuccess,
  })
  return { mutation }
}
