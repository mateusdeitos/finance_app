import { Investments } from '@/types/investments'
import { Transactions } from '@/types/transactions'
import { parseApiError } from '@/utils/apiErrors'

const apiUrl = import.meta.env.VITE_API_URL ?? 'http://localhost:8080'

async function throwApiError(res: Response, fallback: string): Promise<never> {
  const { message } = await parseApiError(res)
  throw new Error(message || fallback)
}

function jsonRequest(method: string, body: unknown): RequestInit {
  return {
    method,
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  }
}

export async function createInvestmentAccount(
  payload: Investments.CreateAccountPayload,
): Promise<Transactions.Account> {
  const res = await fetch(`${apiUrl}/api/investments/accounts`, jsonRequest('POST', payload))
  if (!res.ok) await throwApiError(res, 'Failed to create investment account')
  return res.json()
}

export async function convertToInvestmentAccount(
  accountId: number,
  payload: Investments.ConvertAccountPayload,
): Promise<Transactions.Account> {
  const res = await fetch(
    `${apiUrl}/api/investments/accounts/${accountId}/convert`,
    jsonRequest('POST', payload),
  )
  if (!res.ok) await throwApiError(res, 'Failed to convert account')
  return res.json()
}

export async function fetchInvestmentAssets(accountId?: number): Promise<Investments.Asset[]> {
  const qs = accountId != null ? `?account_id=${accountId}` : ''
  const res = await fetch(`${apiUrl}/api/investments/assets${qs}`, { credentials: 'include' })
  if (!res.ok) await throwApiError(res, 'Failed to fetch investment assets')
  return res.json()
}

export async function createInvestmentAsset(
  accountId: number,
  payload: Investments.CreateAssetPayload,
): Promise<Investments.Asset> {
  const res = await fetch(
    `${apiUrl}/api/investments/accounts/${accountId}/assets`,
    jsonRequest('POST', payload),
  )
  if (!res.ok) await throwApiError(res, 'Failed to create asset')
  return res.json()
}

export async function updateInvestmentAsset(
  assetId: number,
  payload: Investments.AssetInput,
): Promise<Investments.Asset> {
  const res = await fetch(`${apiUrl}/api/investments/assets/${assetId}`, jsonRequest('PUT', payload))
  if (!res.ok) await throwApiError(res, 'Failed to update asset')
  return res.json()
}

export async function deleteInvestmentAsset(assetId: number): Promise<void> {
  const res = await fetch(`${apiUrl}/api/investments/assets/${assetId}`, {
    method: 'DELETE',
    credentials: 'include',
  })
  if (!res.ok) await throwApiError(res, 'Failed to delete asset')
}

export async function fetchInvestmentMovements(assetId: number): Promise<Investments.Movement[]> {
  const res = await fetch(`${apiUrl}/api/investments/assets/${assetId}/movements`, {
    credentials: 'include',
  })
  if (!res.ok) await throwApiError(res, 'Failed to fetch movements')
  return res.json()
}

export async function createInvestmentMovement(
  assetId: number,
  payload: Investments.CreateMovementPayload,
): Promise<Investments.Movement> {
  const res = await fetch(
    `${apiUrl}/api/investments/assets/${assetId}/movements`,
    jsonRequest('POST', payload),
  )
  if (!res.ok) await throwApiError(res, 'Failed to create movement')
  return res.json()
}

export async function deleteInvestmentMovement(movementId: number): Promise<void> {
  const res = await fetch(`${apiUrl}/api/investments/movements/${movementId}`, {
    method: 'DELETE',
    credentials: 'include',
  })
  if (!res.ok) await throwApiError(res, 'Failed to delete movement')
}

export async function fetchLinkableInvestmentTransfers(assetId: number): Promise<Investments.LinkableTransfer[]> {
  const res = await fetch(`${apiUrl}/api/investments/assets/${assetId}/linkable-transfers`, {
    credentials: 'include',
  })
  if (!res.ok) await throwApiError(res, 'Failed to fetch linkable transfers')
  return res.json()
}

export async function linkInvestmentTransfers(
  assetId: number,
  payload: Investments.LinkTransfersPayload,
): Promise<Investments.Asset> {
  const res = await fetch(
    `${apiUrl}/api/investments/assets/${assetId}/link-transfers`,
    jsonRequest('POST', payload),
  )
  if (!res.ok) await throwApiError(res, 'Failed to link transfers')
  return res.json()
}

export async function unlinkInvestmentMovement(movementId: number): Promise<void> {
  const res = await fetch(`${apiUrl}/api/investments/movements/${movementId}/unlink`, {
    method: 'POST',
    credentials: 'include',
  })
  if (!res.ok) await throwApiError(res, 'Failed to unlink movement')
}
