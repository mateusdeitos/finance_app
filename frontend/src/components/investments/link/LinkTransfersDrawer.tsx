import { FormProvider, useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { Alert, Button, Group, Skeleton, Stack, Text } from '@mantine/core'
import { ResponsiveDrawer } from '@/components/ResponsiveDrawer'
import { useDrawerContext } from '@/utils/renderDrawer'
import { useInvestmentLinkableTransfers } from '@/hooks/useInvestmentLinkableTransfers'
import { useLinkInvestmentTransfers } from '@/hooks/useLinkInvestmentTransfers'
import { useInvalidateInvestmentData } from '@/hooks/useInvalidateInvestmentData'
import { Investments } from '@/types/investments'
import { InvestmentsTestIds } from '@/testIds'
import { LinkTransferList } from './LinkTransferList'
import { LinkRemainingSummary } from './LinkRemainingSummary'
import { linkTransfersSchema, type LinkTransfersFormValues } from './linkTransfersSchema'

interface Props {
  asset: Investments.Asset
}

/**
 * Links transfers that already exist (e.g. made before the account was
 * converted) to the asset as aportes/resgates. No transaction is created.
 */
export function LinkTransfersDrawer({ asset }: Props) {
  const { opened, close, reject } = useDrawerContext<Investments.Asset>()
  const { query } = useInvestmentLinkableTransfers(asset.id)
  const invalidateInvestmentData = useInvalidateInvestmentData()
  const { mutation } = useLinkInvestmentTransfers()

  const form = useForm<LinkTransfersFormValues>({
    resolver: zodResolver(linkTransfersSchema),
    defaultValues: { transaction_ids: [], remaining_is_gain: true },
  })

  const transfers = query.data ?? []
  const submit = form.handleSubmit((values) =>
    mutation.mutate(
      { assetId: asset.id, ...values },
      {
        onSuccess: async (updated) => {
          await invalidateInvestmentData()
          close(updated)
        },
      },
    ),
  )

  return (
    <ResponsiveDrawer
      opened={opened}
      onClose={reject}
      title={`Vincular transferências · ${asset.name}`}
      data-testid={InvestmentsTestIds.LinkTransfersDrawer}
    >
      <FormProvider {...form}>
        <form onSubmit={submit} noValidate>
          <Stack gap="md">
            {mutation.error && (
              <Alert color="red" title="Erro" variant="light" data-testid={InvestmentsTestIds.AlertFormError}>
                {mutation.error.message}
              </Alert>
            )}
            <Text size="sm" c="dimmed">
              Selecione transferências já lançadas para esta conta (aportes) ou a partir dela (resgates). Nenhuma
              transação é criada: elas passam a contar no histórico e no valor investido do ativo.
            </Text>
            {query.isLoading ? (
              <Stack gap="xs">
                {Array.from({ length: 3 }).map((_, i) => <Skeleton key={i} height={64} radius="md" />)}
              </Stack>
            ) : transfers.length === 0 ? (
              <Text c="dimmed" ta="center" py="md" data-testid={InvestmentsTestIds.LinkTransfersEmpty}>
                Nenhuma transferência disponível para vincular
              </Text>
            ) : (
              <>
                <LinkTransferList transfers={transfers} />
                <LinkRemainingSummary asset={asset} transfers={transfers} />
                <Group justify="flex-end">
                  <Button type="submit" loading={mutation.isPending} data-testid={InvestmentsTestIds.BtnConfirmLinkTransfers}>
                    Vincular
                  </Button>
                </Group>
              </>
            )}
          </Stack>
        </form>
      </FormProvider>
    </ResponsiveDrawer>
  )
}
