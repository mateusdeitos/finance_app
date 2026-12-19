import { useForm, Controller, useWatch } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { Alert, Button, Group, NumberInput, Stack, Text, TextInput } from '@mantine/core'
import { ResponsiveDrawer } from '@/components/ResponsiveDrawer'
import { ResponsiveSelect } from '@/components/ResponsiveSelect'
import { ResponsiveDateInput } from '@/components/ResponsiveDateInput'
import { CurrencyInput } from '@/components/transactions/form/CurrencyInput'
import { useDrawerContext } from '@/utils/renderDrawer'
import { useAccounts } from '@/hooks/useAccounts'
import { useInvalidateInvestmentData } from '@/hooks/useInvalidateInvestmentData'
import { useCreateInvestmentMovement } from '@/hooks/useCreateInvestmentMovement'
import { Investments } from '@/types/investments'
import { localDateStr } from '@/utils/parseDate'
import { MOVEMENT_KIND_LABELS, isTransferKind } from '@/utils/investments'
import { InvestmentsTestIds } from '@/testIds'

const KIND_HELP: Record<Investments.MovementKind, string> = {
  contribution: 'Transferência da conta de origem para esta conta de investimento.',
  withdrawal: 'Transferência desta conta de investimento para a conta de destino.',
  appreciation: 'Registrada como receita na conta de investimento; aumenta o saldo do ativo.',
  depreciation: 'Registrada como despesa na conta de investimento; reduz o saldo do ativo.',
  dividend: 'Registrados como receita na conta de investimento; ficam como saldo em caixa da conta.',
}

function buildSchema(kind: Investments.MovementKind) {
  return z
    .object({
      amount: z.number().int().positive('Informe um valor maior que zero'),
      date: z.string().min(1, 'Informe a data'),
      description: z.string().optional(),
      account_id: z.string().nullable(),
      quantity: z.number().min(0).optional(),
    })
    .superRefine((values, ctx) => {
      if (isTransferKind(kind) && !values.account_id) {
        ctx.addIssue({
          code: 'custom',
          path: ['account_id'],
          message: kind === 'contribution' ? 'Informe a conta de origem' : 'Informe a conta de destino',
        })
      }
    })
}

type FormValues = z.infer<ReturnType<typeof buildSchema>>

interface Props {
  asset: Investments.Asset
  kind: Investments.MovementKind
}

/** Registers an aporte, resgate, valorização, desvalorização or dividendo for an asset. */
export function MovementDrawer({ asset, kind }: Props) {
  const { opened, close, reject } = useDrawerContext<Investments.Movement>()
  const isTransfer = isTransferKind(kind)
  const { query: accountsQuery } = useAccounts((accounts) =>
    accounts
      .filter((a) => a.is_active && !a.user_connection && a.id !== asset.account_id)
      .map((a) => ({ value: String(a.id), label: a.name })),
  )
  const invalidateInvestmentData = useInvalidateInvestmentData()
  const { mutation } = useCreateInvestmentMovement()

  const form = useForm<FormValues>({
    resolver: zodResolver(buildSchema(kind)),
    defaultValues: { amount: 0, date: localDateStr(new Date()), description: '', account_id: null, quantity: undefined },
  })
  const { control, register, formState: { errors } } = form
  const amount = useWatch({ control, name: 'amount' })

  const submit = form.handleSubmit((values) =>
    mutation.mutate(
      {
        assetId: asset.id,
        payload: {
          kind,
          amount: values.amount,
          date: values.date,
          description: values.description?.trim() || undefined,
          account_id: values.account_id ? Number(values.account_id) : undefined,
          quantity: isTransfer && values.quantity ? values.quantity : undefined,
        },
      },
      {
        onSuccess: async (movement) => {
          await invalidateInvestmentData()
          close(movement)
        },
      },
    ),
  )

  return (
    <ResponsiveDrawer
      opened={opened}
      onClose={reject}
      title={`${MOVEMENT_KIND_LABELS[kind]} · ${asset.name}`}
      data-testid={InvestmentsTestIds.MovementDrawer}
    >
      <form onSubmit={submit} noValidate>
        <Stack gap="md">
          {mutation.error && (
            <Alert color="red" title="Erro" variant="light" data-testid={InvestmentsTestIds.AlertFormError}>
              {mutation.error.message}
            </Alert>
          )}
          <Text size="sm" c="dimmed">{KIND_HELP[kind]}</Text>

          <CurrencyInput
            label="Valor"
            required
            withCalculator
            value={amount}
            onChange={(v) => form.setValue('amount', v, { shouldValidate: form.formState.isSubmitted })}
            error={errors.amount?.message}
            data-testid={InvestmentsTestIds.InputMovementAmount}
          />

          {isTransfer && (
            <Controller
              control={control}
              name="account_id"
              render={({ field }) => (
                <ResponsiveSelect
                  label={kind === 'contribution' ? 'Conta de origem' : 'Conta de destino'}
                  placeholder="Selecione a conta"
                  required
                  searchable
                  data={accountsQuery.data ?? []}
                  value={field.value}
                  onChange={field.onChange}
                  error={errors.account_id?.message}
                  renderOption={({ option }) => (
                    <span data-testid={InvestmentsTestIds.OptionMovementAccount(Number(option.value))}>{option.label}</span>
                  )}
                  data-testid={InvestmentsTestIds.SelectMovementAccount}
                />
              )}
            />
          )}

          <Controller
            control={control}
            name="date"
            render={({ field }) => (
              <ResponsiveDateInput
                label="Data"
                required
                value={field.value}
                onChange={field.onChange}
                error={errors.date?.message}
                data-testid={InvestmentsTestIds.InputMovementDate}
              />
            )}
          />

          <TextInput
            label="Descrição"
            placeholder={`${MOVEMENT_KIND_LABELS[kind]} - ${asset.name}`}
            {...register('description')}
            data-testid={InvestmentsTestIds.InputMovementDescription}
          />

          {isTransfer && (
            <Controller
              control={control}
              name="quantity"
              render={({ field }) => (
                <NumberInput
                  label={kind === 'contribution' ? 'Quantidade comprada' : 'Quantidade vendida'}
                  description="Opcional. Atualiza a quantidade do ativo."
                  min={0}
                  decimalScale={8}
                  decimalSeparator=","
                  thousandSeparator="."
                  allowNegative={false}
                  value={field.value ?? ''}
                  onChange={(v) => field.onChange(typeof v === 'number' ? v : undefined)}
                  data-testid={InvestmentsTestIds.InputMovementQuantity}
                />
              )}
            />
          )}

          <Group justify="flex-end">
            <Button type="submit" loading={mutation.isPending} data-testid={InvestmentsTestIds.BtnSaveMovement}>
              Salvar
            </Button>
          </Group>
        </Stack>
      </form>
    </ResponsiveDrawer>
  )
}
