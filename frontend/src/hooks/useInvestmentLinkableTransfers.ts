import { useQuery, useQueryClient } from '@tanstack/react-query'
import { fetchLinkableInvestmentTransfers } from '@/api/investments'
import { Investments } from '@/types/investments'
import { QueryKeys } from '@/utils/queryKeys'

export function useInvestmentLinkableTransfers<T = Investments.LinkableTransfer[]>(
  assetId: number,
  select?: (data: Investments.LinkableTransfer[]) => T,
) {
  const queryClient = useQueryClient()
  const query = useQuery({
    queryKey: [QueryKeys.InvestmentLinkableTransfers, assetId],
    queryFn: () => fetchLinkableInvestmentTransfers(assetId),
    select,
  })
  const invalidate = () => queryClient.invalidateQueries({ queryKey: [QueryKeys.InvestmentLinkableTransfers] })
  return { query, invalidate }
}
