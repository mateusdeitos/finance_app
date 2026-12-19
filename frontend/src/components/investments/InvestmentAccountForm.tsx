import { useForm, FormProvider, useWatch } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { Alert, Button, Group, Stack, Text, TextInput, Textarea } from '@mantine/core'
import { ColorSwatchPicker, DEFAULT_AVATAR_COLOR } from '@/components/accounts/ColorSwatchPicker'
import { ShortcutHint, MOD_LABEL } from '@/components/ShortcutHint'
import { AssetListFields } from './AssetListFields'
import { assetListSchema, emptyAsset, toAssetInput } from './assetSchema'
import { Investments } from '@/types/investments'
import { formatBalance } from '@/utils/formatCents'
import { InvestmentsTestIds } from '@/testIds'

const schema = assetListSchema.extend({
  name: z.string().trim().min(1, 'Nome é obrigatório'),
  description: z.string().optional(),
  avatar_background_color: z.string().regex(/^#[0-9a-fA-F]{6}$/),
})

type FormValues = z.infer<typeof schema>

interface Props {
  onSubmit: (payload: Investments.CreateAccountPayload) => void
  isPending: boolean
  error?: string
}

/** New investment account: account data plus at least one asset. */
export function InvestmentAccountForm({ onSubmit, isPending, error }: Props) {
  const form = useForm<FormValues>({
    resolver: zodResolver(schema),
    defaultValues: {
      name: '',
      description: '',
      avatar_background_color: DEFAULT_AVATAR_COLOR,
      assets: [emptyAsset()],
    },
  })
  const { register, handleSubmit, setValue, control, formState: { errors } } = form
  const avatarColor = useWatch({ control, name: 'avatar_background_color' })
  const assets = useWatch({ control, name: 'assets' })
  const total = (assets ?? []).reduce((sum, a) => sum + (a?.current_balance ?? 0), 0)

  const submit = handleSubmit((values) =>
    onSubmit({
      name: values.name.trim(),
      description: values.description || undefined,
      avatar_background_color: values.avatar_background_color,
      assets: values.assets.map(toAssetInput),
    }),
  )

  function handleKeyDown(e: React.KeyboardEvent<HTMLFormElement>) {
    if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') {
      e.preventDefault()
      void submit()
    }
  }

  return (
    <FormProvider {...form}>
      <form onSubmit={submit} onKeyDown={handleKeyDown} noValidate data-testid={InvestmentsTestIds.InvestmentAccountForm}>
        <Stack gap="md">
          {error && (
            <Alert color="red" title="Erro" variant="light" data-testid={InvestmentsTestIds.AlertFormError}>
              {error}
            </Alert>
          )}

          <TextInput
            label="Nome"
            placeholder="Ex.: Investimentos XP"
            required
            {...register('name')}
            error={errors.name?.message}
            data-testid={InvestmentsTestIds.InputAccountName}
          />

          <Textarea label="Descrição" autosize minRows={2} {...register('description')} />

          <ColorSwatchPicker
            label="Cor do avatar"
            value={avatarColor}
            onChange={(hex) => setValue('avatar_background_color', hex)}
          />

          <AssetListFields />

          <Text size="sm" c="dimmed">
            Saldo inicial da conta: <b>{formatBalance(total)}</b> (soma do saldo atual dos ativos)
          </Text>

          <Group justify="flex-end" mt="sm">
            <Button
              type="submit"
              loading={isPending}
              rightSection={<ShortcutHint keys={[MOD_LABEL, '↵']} />}
              data-testid={InvestmentsTestIds.BtnSaveAccount}
            >
              Salvar
            </Button>
          </Group>
        </Stack>
      </form>
    </FormProvider>
  )
}
