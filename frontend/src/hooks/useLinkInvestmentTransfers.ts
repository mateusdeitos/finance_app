import { useMutation } from '@tanstack/react-query'
import { linkInvestmentTransfers } from '@/api/investments'
import { Investments } from '@/types/investments'

interface Options {
  onSuccess?: () => void
}

export function useLinkInvestmentTransfers({ onSuccess }: Options = {}) {
  const mutation = useMutation({
    mutationFn: ({ assetId, ...payload }: { assetId: number } & Investments.LinkTransfersPayload) =>
      linkInvestmentTransfers(assetId, payload),
    onSuccess,
  })
  return { mutation }
}
