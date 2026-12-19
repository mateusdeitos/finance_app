import { Button, Skeleton, Stack, Text } from '@mantine/core'
import { Link } from '@tanstack/react-router'
import { useAccounts } from '@/hooks/useAccounts'
import { useInvestmentAssets } from '@/hooks/useInvestmentAssets'
import { useDeleteInvestmentAsset } from '@/hooks/useDeleteInvestmentAsset'
import { useInvalidateInvestmentData } from '@/hooks/useInvalidateInvestmentData'
import { PullToRefresh } from '@/components/PullToRefresh'
import { InvestmentAccountSection } from '@/components/investments/InvestmentAccountSection'
import { AssetDrawer } from '@/components/investments/AssetDrawer'
import { MovementDrawer } from '@/components/investments/MovementDrawer'
import { LinkTransfersDrawer } from '@/components/investments/link/LinkTransfersDrawer'
import { AssetHistoryDrawer } from '@/components/investments/AssetHistoryDrawer'
import { ConfirmActionDrawer } from '@/components/notifications/ConfirmActionDrawer'
import type { AssetAction } from '@/components/investments/AssetCard'
import { renderDrawer } from '@/utils/renderDrawer'
import { Transactions } from '@/types/transactions'
import { Investments } from '@/types/investments'
import { InvestmentsTestIds } from '@/testIds'

export function InvestmentsPage() {
  const { query: accountsQuery, invalidate: invalidateAccounts } = useAccounts((accounts) =>
    accounts.filter((a) => a.is_active && a.type === 'investment'),
  )
  const { invalidate: invalidateAssets } = useInvestmentAssets()
  const invalidateInvestmentData = useInvalidateInvestmentData()
  const { mutation: deleteAssetMutation } = useDeleteInvestmentAsset({ onSuccess: () => void invalidateAssets() })

  function handleNewAsset(account: Transactions.Account) {
    void renderDrawer<Investments.Asset>(() => <AssetDrawer accountId={account.id} />).catch(() => undefined)
  }

  async function handleAssetAction(asset: Investments.Asset, action: AssetAction) {
    switch (action) {
      case 'history':
        await renderDrawer<void>(() => <AssetHistoryDrawer asset={asset} />).catch(() => undefined)
        return
      case 'edit':
        await renderDrawer<Investments.Asset>(() => <AssetDrawer asset={asset} />).catch(() => undefined)
        return
      case 'link':
        await renderDrawer<Investments.Asset>(() => <LinkTransfersDrawer asset={asset} />).catch(() => undefined)
        return
      case 'delete':
        try {
          await renderDrawer<void>(() => (
            <ConfirmActionDrawer
              title="Excluir ativo"
              message={`Excluir "${asset.name}"? As transações já registradas para ele continuam na conta.`}
              confirmLabel="Excluir"
              drawerTestId={InvestmentsTestIds.DeleteAssetModal}
              confirmTestId={InvestmentsTestIds.BtnConfirmDeleteAsset}
            />
          ))
          deleteAssetMutation.mutate(asset.id)
        } catch {
          // dismissed
        }
        return
      default:
        await renderDrawer<Investments.Movement>(() => <MovementDrawer asset={asset} kind={action} />).catch(
          () => undefined,
        )
    }
  }

  const accounts = accountsQuery.data ?? []

  return (
    <PullToRefresh onRefresh={() => Promise.all([invalidateAccounts(), invalidateInvestmentData()])}>
      <Stack gap="md" data-testid={InvestmentsTestIds.Page}>
        <Text fw={700} size="xl">Investimentos</Text>

        {accountsQuery.isLoading ? (
          <Stack gap="sm">
            {Array.from({ length: 2 }).map((_, i) => <Skeleton key={i} height={120} radius="md" />)}
          </Stack>
        ) : accounts.length === 0 ? (
          <Stack align="center" gap="sm" py="xl" data-testid={InvestmentsTestIds.EmptyState}>
            <Text c="dimmed" ta="center">
              Você ainda não tem contas de investimento. Crie uma nova conta do tipo Investimento ou
              converta uma conta existente na tela de Contas.
            </Text>
            <Button component={Link} to="/accounts" variant="light">Ir para Contas</Button>
          </Stack>
        ) : (
          <Stack gap="xl">
            {accounts.map((account) => (
              <InvestmentAccountSection
                key={account.id}
                account={account}
                onNewAsset={handleNewAsset}
                onAssetAction={handleAssetAction}
              />
            ))}
          </Stack>
        )}
      </Stack>
    </PullToRefresh>
  )
}
