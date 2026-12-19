export const InvestmentsTestIds = {
  // Account type toggle (new account drawer)
  SegmentAccountType: 'segmented_account_type',
  /** type ∈ 'checking' | 'investment' */
  SegmentAccountTypeOption: (type: string) => `segment_account_type_${type}` as const,
  InvestmentAccountForm: 'form_investment_account',
  InputAccountName: 'input_investment_account_name',
  BtnSaveAccount: 'btn_investment_account_save',
  AlertFormError: 'alert_investment_form_error',

  // Asset fields (indexed inside the asset list)
  AssetFieldset: (index: number) => `fieldset_asset_${index}` as const,
  InputAssetName: (index: number) => `input_asset_name_${index}` as const,
  SelectAssetType: (index: number) => `select_asset_type_${index}` as const,
  OptionAssetType: (type: string) => `option_asset_type_${type}` as const,
  InputAssetBroker: (index: number) => `input_asset_broker_${index}` as const,
  OptionBroker: (broker: string) => `option_broker_${broker.replace(/\W+/g, '_').toLowerCase()}` as const,
  InputAssetBalance: (index: number) => `input_asset_balance_${index}` as const,
  InputAssetQuantity: (index: number) => `input_asset_quantity_${index}` as const,
  BtnAddAsset: 'btn_add_asset',
  BtnRemoveAsset: (index: number) => `btn_remove_asset_${index}` as const,

  // Accounts page entry points
  BadgeInvestment: 'badge_account_investment',
  BtnConvertAccount: 'btn_account_convert_investment',
  BtnOpenInvestments: 'btn_account_open_investments',
  ConvertDrawer: 'drawer_convert_investment',
  BtnConfirmConvert: 'btn_confirm_convert_investment',
  ConvertAccountBalance: 'text_convert_account_balance',
  ConvertAssetsTotal: 'text_convert_assets_total',
  ConvertDifference: 'text_convert_difference',
  SwitchAdjustBalance: 'switch_convert_adjust_balance',

  // Investments page
  Page: 'page_investments',
  EmptyState: 'investments_empty_state',
  AccountSection: (accountId: number) => `section_investment_account_${accountId}` as const,
  AccountTotal: (accountId: number) => `text_investment_account_total_${accountId}` as const,
  AccountCash: (accountId: number) => `text_investment_account_cash_${accountId}` as const,
  BtnNewAsset: (accountId: number) => `btn_new_asset_${accountId}` as const,
  AssetCard: (assetId: number) => `card_asset_${assetId}` as const,
  AssetBalance: (assetId: number) => `text_asset_balance_${assetId}` as const,
  AssetQuantity: (assetId: number) => `text_asset_quantity_${assetId}` as const,
  AssetResult: (assetId: number) => `text_asset_result_${assetId}` as const,
  BtnAssetMenu: (assetId: number) => `btn_asset_menu_${assetId}` as const,
  /** kind ∈ contribution | withdrawal | appreciation | depreciation | dividend */
  BtnAssetMovement: (assetId: number, kind: string) => `btn_asset_${kind}_${assetId}` as const,
  BtnAssetHistory: (assetId: number) => `btn_asset_history_${assetId}` as const,
  BtnAssetLinkTransfers: (assetId: number) => `btn_asset_link_transfers_${assetId}` as const,
  BtnAssetEdit: (assetId: number) => `btn_asset_edit_${assetId}` as const,
  BtnAssetDelete: (assetId: number) => `btn_asset_delete_${assetId}` as const,
  DeleteAssetModal: 'modal_delete_asset',
  BtnConfirmDeleteAsset: 'btn_confirm_delete_asset',

  // Asset drawer
  AssetDrawer: 'drawer_asset',
  SwitchAddToAccountBalance: 'switch_add_to_account_balance',
  BtnSaveAsset: 'btn_asset_save',

  // Movement drawer
  MovementDrawer: 'drawer_investment_movement',
  InputMovementAmount: 'input_movement_amount',
  InputMovementDate: 'input_movement_date',
  InputMovementDescription: 'input_movement_description',
  SelectMovementAccount: 'select_movement_account',
  OptionMovementAccount: (accountId: number) => `option_movement_account_${accountId}` as const,
  InputMovementQuantity: 'input_movement_quantity',
  BtnSaveMovement: 'btn_movement_save',

  // Link transfers drawer
  LinkTransfersDrawer: 'drawer_link_transfers',
  LinkTransfersEmpty: 'link_transfers_empty',
  CheckboxLinkTransfer: (transactionId: number) => `checkbox_link_transfer_${transactionId}` as const,
  LinkRemaining: 'text_link_remaining',
  SwitchRemainingIsGain: 'switch_link_remaining_is_gain',
  BtnConfirmLinkTransfers: 'btn_confirm_link_transfers',

  // History drawer
  HistoryDrawer: 'drawer_asset_history',
  BtnUnlinkMovement: (movementId: number) => `btn_unlink_movement_${movementId}` as const,
  MovementRow: (movementId: number) => `row_investment_movement_${movementId}` as const,
  BtnDeleteMovement: (movementId: number) => `btn_delete_movement_${movementId}` as const,
} as const
