import { useMutation } from '@tanstack/react-query'
import { deleteInvestmentAsset } from '@/api/investments'

interface Options {
  onSuccess?: () => void
}

export function useDeleteInvestmentAsset({ onSuccess }: Options = {}) {
  const mutation = useMutation({
    mutationFn: (assetId: number) => deleteInvestmentAsset(assetId),
    onSuccess,
  })
  return { mutation }
}
