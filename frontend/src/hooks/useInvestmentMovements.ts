import { useQuery, useQueryClient } from '@tanstack/react-query'
import { fetchInvestmentMovements } from '@/api/investments'
import { Investments } from '@/types/investments'
import { QueryKeys } from '@/utils/queryKeys'

export function useInvestmentMovements<T = Investments.Movement[]>(
  assetId: number,
  select?: (data: Investments.Movement[]) => T,
) {
  const queryClient = useQueryClient()
  const query = useQuery({
    queryKey: [QueryKeys.InvestmentMovements, assetId],
    queryFn: () => fetchInvestmentMovements(assetId),
    select,
  })
  const invalidate = () => queryClient.invalidateQueries({ queryKey: [QueryKeys.InvestmentMovements] })
  return { query, invalidate }
}
