import { ActionIcon, Badge, Button, Card, Group, Menu, SimpleGrid, Stack, Text } from '@mantine/core'
import {
  IconArrowUpRight,
  IconCoin,
  IconDots,
  IconHistory,
  IconLink,
  IconPencil,
  IconPlus,
  IconTrash,
  IconTrendingDown,
  IconTrendingUp,
} from '@tabler/icons-react'
import { Investments } from '@/types/investments'
import { formatBalance, formatSignedCents } from '@/utils/formatCents'
import {
  ASSET_TYPE_LABELS,
  assetNetResult,
  formatAssetReturn,
  formatQuantity,
} from '@/utils/investments'
import { InvestmentsTestIds } from '@/testIds'

export type AssetAction = Investments.MovementKind | 'history' | 'link' | 'edit' | 'delete'

interface Props {
  asset: Investments.Asset
  onAction: (asset: Investments.Asset, action: AssetAction) => void
}

/** Asset position, result and the actions to register movements. */
export function AssetCard({ asset, onAction }: Props) {
  const summary = asset.summary
  const net = summary ? assetNetResult(summary) : 0
  const ret = formatAssetReturn(asset)

  return (
    <Card withBorder radius="md" p="md" data-testid={InvestmentsTestIds.AssetCard(asset.id)}>
      <Stack gap="sm">
        <Group justify="space-between" align="flex-start" wrap="nowrap">
          <Stack gap={2} style={{ minWidth: 0 }}>
            <Group gap="xs">
              <Text fw={600} truncate>{asset.name}</Text>
              <Badge size="xs" variant="light">{ASSET_TYPE_LABELS[asset.asset_type] ?? asset.asset_type}</Badge>
            </Group>
            {asset.broker && <Text size="xs" c="dimmed">{asset.broker}</Text>}
          </Stack>
          <Menu position="bottom-end" withinPortal>
            <Menu.Target>
              <ActionIcon variant="subtle" color="gray" aria-label="Mais ações" data-testid={InvestmentsTestIds.BtnAssetMenu(asset.id)}>
                <IconDots size={16} />
              </ActionIcon>
            </Menu.Target>
            <Menu.Dropdown>
              <Menu.Item leftSection={<IconArrowUpRight size={14} />} onClick={() => onAction(asset, 'withdrawal')} data-testid={InvestmentsTestIds.BtnAssetMovement(asset.id, 'withdrawal')}>
                Resgate
              </Menu.Item>
              <Menu.Item leftSection={<IconHistory size={14} />} onClick={() => onAction(asset, 'history')} data-testid={InvestmentsTestIds.BtnAssetHistory(asset.id)}>
                Histórico
              </Menu.Item>
              <Menu.Item leftSection={<IconLink size={14} />} onClick={() => onAction(asset, 'link')} data-testid={InvestmentsTestIds.BtnAssetLinkTransfers(asset.id)}>
                Vincular transferências
              </Menu.Item>
              <Menu.Item leftSection={<IconPencil size={14} />} onClick={() => onAction(asset, 'edit')} data-testid={InvestmentsTestIds.BtnAssetEdit(asset.id)}>
                Editar ativo
              </Menu.Item>
              <Menu.Item color="red" leftSection={<IconTrash size={14} />} onClick={() => onAction(asset, 'delete')} data-testid={InvestmentsTestIds.BtnAssetDelete(asset.id)}>
                Excluir ativo
              </Menu.Item>
            </Menu.Dropdown>
          </Menu>
        </Group>

        <SimpleGrid cols={{ base: 2, sm: 3 }} spacing="xs">
          <Stack gap={0}>
            <Text size="xs" c="dimmed">Saldo atual</Text>
            <Text fw={700} data-testid={InvestmentsTestIds.AssetBalance(asset.id)}>
              {formatBalance(summary?.current_balance ?? asset.initial_balance)}
            </Text>
          </Stack>
          <Stack gap={0}>
            <Text size="xs" c="dimmed">Quantidade</Text>
            <Text fw={600} data-testid={InvestmentsTestIds.AssetQuantity(asset.id)}>
              {formatQuantity(summary?.quantity ?? asset.initial_quantity)}
            </Text>
          </Stack>
          <Stack gap={0}>
            <Text size="xs" c="dimmed">Resultado</Text>
            <Text fw={600} c={net >= 0 ? 'teal' : 'red'} data-testid={InvestmentsTestIds.AssetResult(asset.id)}>
              {formatSignedCents(net)}{ret ? ` (${ret})` : ''}
            </Text>
          </Stack>
        </SimpleGrid>

        {summary && (
          <Text size="xs" c="dimmed">
            Aportes {formatBalance(summary.contributions)} · Valorização {formatBalance(summary.appreciation)} ·
            Desvalorização {formatBalance(summary.depreciation)} · Dividendos {formatBalance(summary.dividends)}
            {summary.withdrawals > 0 ? ` · Resgates ${formatBalance(summary.withdrawals)}` : ''}
          </Text>
        )}

        <SimpleGrid cols={{ base: 2, sm: 4 }} spacing="xs">
          <Button size="xs" variant="light" leftSection={<IconPlus size={14} />} onClick={() => onAction(asset, 'contribution')} data-testid={InvestmentsTestIds.BtnAssetMovement(asset.id, 'contribution')}>
            Aporte
          </Button>
          <Button size="xs" variant="light" color="teal" leftSection={<IconTrendingUp size={14} />} onClick={() => onAction(asset, 'appreciation')} data-testid={InvestmentsTestIds.BtnAssetMovement(asset.id, 'appreciation')}>
            Valorização
          </Button>
          <Button size="xs" variant="light" color="red" leftSection={<IconTrendingDown size={14} />} onClick={() => onAction(asset, 'depreciation')} data-testid={InvestmentsTestIds.BtnAssetMovement(asset.id, 'depreciation')}>
            Desvalorização
          </Button>
          <Button size="xs" variant="light" color="grape" leftSection={<IconCoin size={14} />} onClick={() => onAction(asset, 'dividend')} data-testid={InvestmentsTestIds.BtnAssetMovement(asset.id, 'dividend')}>
            Dividendos
          </Button>
        </SimpleGrid>
      </Stack>
    </Card>
  )
}
