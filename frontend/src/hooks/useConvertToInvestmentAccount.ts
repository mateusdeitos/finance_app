import { useMutation } from '@tanstack/react-query'
import { convertToInvestmentAccount } from '@/api/investments'
import { Investments } from '@/types/investments'

interface Options {
  onSuccess?: () => void
}

export function useConvertToInvestmentAccount({ onSuccess }: Options = {}) {
  const mutation = useMutation({
    mutationFn: ({ accountId, assets }: { accountId: number; assets: Investments.AssetInput[] }) =>
      convertToInvestmentAccount(accountId, assets),
    onSuccess,
  })
  return { mutation }
}
