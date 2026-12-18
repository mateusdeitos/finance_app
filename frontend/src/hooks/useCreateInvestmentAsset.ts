import { useMutation } from '@tanstack/react-query'
import { createInvestmentAsset } from '@/api/investments'
import { Investments } from '@/types/investments'

interface Options {
  onSuccess?: () => void
}

export function useCreateInvestmentAsset({ onSuccess }: Options = {}) {
  const mutation = useMutation({
    mutationFn: ({ accountId, payload }: { accountId: number; payload: Investments.CreateAssetPayload }) =>
      createInvestmentAsset(accountId, payload),
    onSuccess,
  })
  return { mutation }
}
