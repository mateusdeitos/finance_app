import { z } from 'zod'

export const linkTransfersSchema = z.object({
  transaction_ids: z.array(z.number().int()).min(1, 'Selecione ao menos uma transferência'),
  remaining_is_gain: z.boolean(),
})

export type LinkTransfersFormValues = z.infer<typeof linkTransfersSchema>
