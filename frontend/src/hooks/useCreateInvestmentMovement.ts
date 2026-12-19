import { useMutation } from '@tanstack/react-query'
import { createInvestmentMovement } from '@/api/investments'
import { Investments } from '@/types/investments'

interface Options {
  onSuccess?: () => void
}

export function useCreateInvestmentMovement({ onSuccess }: Options = {}) {
  const mutation = useMutation({
    mutationFn: ({ assetId, payload }: { assetId: number; payload: Investments.CreateMovementPayload }) =>
      createInvestmentMovement(assetId, payload),
    onSuccess,
  })
  return { mutation }
}
