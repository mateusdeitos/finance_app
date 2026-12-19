import { useMutation } from '@tanstack/react-query'
import { createInvestmentAccount } from '@/api/investments'
import { Investments } from '@/types/investments'

interface Options {
  onSuccess?: () => void
}

export function useCreateInvestmentAccount({ onSuccess }: Options = {}) {
  const mutation = useMutation({
    mutationFn: (payload: Investments.CreateAccountPayload) => createInvestmentAccount(payload),
    onSuccess,
  })
  return { mutation }
}
