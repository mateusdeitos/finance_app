import { useMutation } from '@tanstack/react-query'
import { unlinkInvestmentMovement } from '@/api/investments'

interface Options {
  onSuccess?: () => void
}

export function useUnlinkInvestmentMovement({ onSuccess }: Options = {}) {
  const mutation = useMutation({
    mutationFn: (movementId: number) => unlinkInvestmentMovement(movementId),
    onSuccess,
  })
  return { mutation }
}
