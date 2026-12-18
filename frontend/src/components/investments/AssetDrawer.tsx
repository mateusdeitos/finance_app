import { useForm, FormProvider, Controller } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { Alert, Button, Group, Stack, Switch } from '@mantine/core'
import { ResponsiveDrawer } from '@/components/ResponsiveDrawer'
import { useDrawerContext } from '@/utils/renderDrawer'
import { useAccounts } from '@/hooks/useAccounts'
import { useInvestmentAssets } from '@/hooks/useInvestmentAssets'
import { useCreateInvestmentAsset } from '@/hooks/useCreateInvestmentAsset'
import { useUpdateInvestmentAsset } from '@/hooks/useUpdateInvestmentAsset'
import { AssetFields } from './AssetFields'
import { assetFromModel, assetSchema, emptyAsset, toAssetInput } from './assetSchema'
import { Investments } from '@/types/investments'
import { InvestmentsTestIds } from '@/testIds'

const schema = assetSchema.extend({ add_to_account_balance: z.boolean() })
type FormValues = z.infer<typeof schema>

type Props =
  | { accountId: number; asset?: undefined }
  | { accountId?: undefined; asset: Investments.Asset }

/** Adds an asset to an investment account, or edits an existing one. */
export function AssetDrawer({ accountId, asset }: Props) {
  const { opened, close, reject } = useDrawerContext<Investments.Asset>()
  const { invalidate: invalidateAccounts } = useAccounts()
  const { invalidate: invalidateAssets } = useInvestmentAssets()
  const { mutation: createMutation } = useCreateInvestmentAsset()
  const { mutation: updateMutation } = useUpdateInvestmentAsset()
  const isEdit = !!asset

  const form = useForm<FormValues>({
    resolver: zodResolver(schema),
    defaultValues: { ...(asset ? assetFromModel(asset) : emptyAsset()), add_to_account_balance: true },
  })

  async function onSaved(saved: Investments.Asset) {
    await Promise.all([invalidateAssets(), invalidateAccounts()])
    close(saved)
  }

  const submit = form.handleSubmit((values) => {
    const input = toAssetInput(values)
    if (asset) {
      updateMutation.mutate({ assetId: asset.id, payload: input }, { onSuccess: onSaved })
    } else if (accountId != null) {
      createMutation.mutate(
        { accountId, payload: { ...input, add_to_account_balance: values.add_to_account_balance } },
        { onSuccess: onSaved },
      )
    }
  })

  const error = (createMutation.error ?? updateMutation.error)?.message

  return (
    <ResponsiveDrawer
      opened={opened}
      onClose={reject}
      title={isEdit ? 'Editar ativo' : 'Novo ativo'}
      data-testid={InvestmentsTestIds.AssetDrawer}
    >
      <FormProvider {...form}>
        <form onSubmit={submit} noValidate>
          <Stack gap="md">
            {error && (
              <Alert color="red" title="Erro" variant="light" data-testid={InvestmentsTestIds.AlertFormError}>
                {error}
              </Alert>
            )}
            <AssetFields
              prefix=""
              index={0}
              balanceLabel={isEdit ? 'Saldo inicial do ativo' : 'Saldo atual'}
              balanceDescription={
                isEdit ? 'Saldo informado no cadastro; aportes e valorizações são somados a ele.' : undefined
              }
            />
            {!isEdit && (
              <Controller
                control={form.control}
                name="add_to_account_balance"
                render={({ field }) => (
                  <Switch
                    checked={field.value}
                    onChange={(e) => field.onChange(e.currentTarget.checked)}
                    label="Somar ao saldo da conta"
                    description="Desmarque se o ativo foi comprado com dinheiro que já estava no saldo da conta."
                    data-testid={InvestmentsTestIds.SwitchAddToAccountBalance}
                  />
                )}
              />
            )}
            <Group justify="flex-end">
              <Button
                type="submit"
                loading={createMutation.isPending || updateMutation.isPending}
                data-testid={InvestmentsTestIds.BtnSaveAsset}
              >
                Salvar
              </Button>
            </Group>
          </Stack>
        </form>
      </FormProvider>
    </ResponsiveDrawer>
  )
}
