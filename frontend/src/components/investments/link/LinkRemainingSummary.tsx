import { Controller, useFormContext, useWatch } from 'react-hook-form'
import { Card, Group, Stack, Switch, Text } from '@mantine/core'
import { Investments } from '@/types/investments'
import { formatBalance } from '@/utils/formatCents'
import { signedTransferAmount } from '@/utils/investments'
import { InvestmentsTestIds } from '@/testIds'
import type { LinkTransfersFormValues } from './linkTransfersSchema'

interface Props {
  asset: Investments.Asset
  transfers: Investments.LinkableTransfer[]
}

/**
 * Shown when transfers made before the asset registration are selected: their
 * amount leaves the initial balance, and the user says whether what remains of
 * it was return (gain) or money invested without a recorded transfer.
 */
export function LinkRemainingSummary({ asset, transfers }: Props) {
  const { control } = useFormContext<LinkTransfersFormValues>()
  const selectedIds = useWatch({ control, name: 'transaction_ids' })

  const selected = new Set(selectedIds ?? [])
  const prior = transfers.filter((t) => t.before_registration && selected.has(t.transaction_id))
  if (prior.length === 0) return null

  const priorNet = prior.reduce((sum, t) => sum + signedTransferAmount(t), 0)
  const remaining = asset.initial_balance - priorNet

  return (
    <Card withBorder radius="md" p="sm">
      <Stack gap="xs">
        <Group justify="space-between" wrap="nowrap">
          <Text size="xs" c="dimmed">Saldo informado no cadastro</Text>
          <Text size="sm">{formatBalance(asset.initial_balance)}</Text>
        </Group>
        <Group justify="space-between" wrap="nowrap">
          <Text size="xs" c="dimmed">Transferências anteriores ao cadastro</Text>
          <Text size="sm">{formatBalance(priorNet)}</Text>
        </Group>
        <Group justify="space-between" wrap="nowrap">
          <Text size="xs" c="dimmed">Restante</Text>
          <Text size="sm" fw={600} c={remaining < 0 ? 'red' : undefined} data-testid={InvestmentsTestIds.LinkRemaining}>
            {formatBalance(remaining)}
          </Text>
        </Group>
        <Controller
          control={control}
          name="remaining_is_gain"
          render={({ field }) => (
            <Switch
              checked={field.value}
              onChange={(e) => field.onChange(e.currentTarget.checked)}
              label={remaining < 0 ? 'Considerar o restante como prejuízo anterior ao cadastro' : 'Considerar o restante como rendimento anterior ao cadastro'}
              description={
                field.value
                  ? 'O valor investido passa a ser só o das transferências vinculadas; o restante entra no resultado do ativo.'
                  : 'O restante continua contando como valor investido (dinheiro aplicado sem transferência registrada).'
              }
              data-testid={InvestmentsTestIds.SwitchRemainingIsGain}
            />
          )}
        />
      </Stack>
    </Card>
  )
}
