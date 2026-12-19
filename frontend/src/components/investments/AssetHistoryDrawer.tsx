import { ActionIcon, Badge, Group, Paper, Skeleton, Stack, Text } from '@mantine/core'
import { IconLinkOff, IconTrash } from '@tabler/icons-react'
import { ResponsiveDrawer } from '@/components/ResponsiveDrawer'
import { useDrawerContext } from '@/utils/renderDrawer'
import { useAccounts } from '@/hooks/useAccounts'
import { useInvestmentMovements } from '@/hooks/useInvestmentMovements'
import { useDeleteInvestmentMovement } from '@/hooks/useDeleteInvestmentMovement'
import { useUnlinkInvestmentMovement } from '@/hooks/useUnlinkInvestmentMovement'
import { useInvalidateInvestmentData } from '@/hooks/useInvalidateInvestmentData'
import { Investments } from '@/types/investments'
import { formatBalance } from '@/utils/formatCents'
import { parseDate } from '@/utils/parseDate'
import { MOVEMENT_KIND_LABELS, formatQuantity, isTransferKind, movementSign } from '@/utils/investments'
import { InvestmentsTestIds } from '@/testIds'

const KIND_COLOR: Record<Investments.MovementKind, string> = {
  contribution: 'blue',
  withdrawal: 'orange',
  appreciation: 'teal',
  depreciation: 'red',
  dividend: 'grape',
}

const dateFormatter = new Intl.DateTimeFormat('pt-BR')

interface Props {
  asset: Investments.Asset
}

/**
 * Lists the asset's movements (newest first). Delete removes the movement and
 * its transaction; unlink (aportes/resgates only) keeps the transfer.
 */
export function AssetHistoryDrawer({ asset }: Props) {
  const { opened, reject } = useDrawerContext<void>()
  const { query } = useInvestmentMovements(asset.id)
  const { query: accountNames } = useAccounts((accounts) => new Map(accounts.map((a) => [a.id, a.name])))
  const invalidateInvestmentData = useInvalidateInvestmentData()
  const { mutation: deleteMutation } = useDeleteInvestmentMovement({
    onSuccess: () => void invalidateInvestmentData(),
  })
  const { mutation: unlinkMutation } = useUnlinkInvestmentMovement({
    onSuccess: () => void invalidateInvestmentData(),
  })

  return (
    <ResponsiveDrawer
      opened={opened}
      onClose={reject}
      title={`Histórico · ${asset.name}`}
      data-testid={InvestmentsTestIds.HistoryDrawer}
    >
      {query.isLoading ? (
        <Stack gap="xs">
          {Array.from({ length: 3 }).map((_, i) => <Skeleton key={i} height={56} radius="md" />)}
        </Stack>
      ) : (query.data ?? []).length === 0 ? (
        <Text c="dimmed" ta="center" py="md">Nenhuma movimentação registrada</Text>
      ) : (
        <Stack gap="xs">
          {(query.data ?? []).map((m) => {
            const counterpart = m.counterpart_account_id != null
              ? accountNames.data?.get(m.counterpart_account_id)
              : undefined
            return (
              <Paper key={m.id} withBorder radius="md" p="sm" data-testid={InvestmentsTestIds.MovementRow(m.id)}>
                <Group justify="space-between" wrap="nowrap" align="flex-start">
                  <Stack gap={2} style={{ minWidth: 0 }}>
                    <Group gap="xs">
                      <Badge size="xs" variant="light" color={KIND_COLOR[m.kind]}>{MOVEMENT_KIND_LABELS[m.kind]}</Badge>
                      <Text size="xs" c="dimmed">{dateFormatter.format(parseDate(m.date))}</Text>
                    </Group>
                    <Text size="sm" truncate>{m.description}</Text>
                    {(counterpart || m.quantity) && (
                      <Text size="xs" c="dimmed">
                        {counterpart && (m.kind === 'contribution' ? `De: ${counterpart}` : `Para: ${counterpart}`)}
                        {counterpart && m.quantity ? ' · ' : ''}
                        {m.quantity ? `Qtd: ${formatQuantity(m.quantity)}` : ''}
                      </Text>
                    )}
                  </Stack>
                  <Group gap={4} wrap="nowrap">
                    <Text size="sm" fw={600} c={movementSign(m.kind) > 0 ? 'teal' : 'red'}>
                      {formatBalance(movementSign(m.kind) * m.amount)}
                    </Text>
                    {isTransferKind(m.kind) && (
                      <ActionIcon
                        variant="subtle"
                        color="gray"
                        aria-label="Desvincular (mantém a transferência)"
                        title="Desvincular (mantém a transferência)"
                        loading={unlinkMutation.isPending && unlinkMutation.variables === m.id}
                        onClick={() => unlinkMutation.mutate(m.id)}
                        data-testid={InvestmentsTestIds.BtnUnlinkMovement(m.id)}
                      >
                        <IconLinkOff size={16} />
                      </ActionIcon>
                    )}
                    <ActionIcon
                      variant="subtle"
                      color="red"
                      aria-label="Excluir movimentação"
                      loading={deleteMutation.isPending && deleteMutation.variables === m.id}
                      onClick={() => deleteMutation.mutate(m.id)}
                      data-testid={InvestmentsTestIds.BtnDeleteMovement(m.id)}
                    >
                      <IconTrash size={16} />
                    </ActionIcon>
                  </Group>
                </Group>
              </Paper>
            )
          })}
        </Stack>
      )}
    </ResponsiveDrawer>
  )
}
