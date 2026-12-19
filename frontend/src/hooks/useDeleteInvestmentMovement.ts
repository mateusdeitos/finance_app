import { useMutation } from '@tanstack/react-query'
import { deleteInvestmentMovement } from '@/api/investments'

interface Options {
  onSuccess?: () => void
}

export function useDeleteInvestmentMovement({ onSuccess }: Options = {}) {
  const mutation = useMutation({
    mutationFn: (movementId: number) => deleteInvestmentMovement(movementId),
    onSuccess,
  })
  return { mutation }
}
