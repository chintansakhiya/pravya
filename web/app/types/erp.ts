// Shapes returned by the Go API. All *_paise fields are whole paise.

export type WorkStatus = 'pending' | 'in_progress' | 'done'
export type PayType = 'daily' | 'piece'

export interface Labor {
  id: string
  name: string
  phone: string | null
  daily_rate_paise: number
  unpaid_paise: number
  advance_paise: number
  total_paise: number
}

export interface PieceRate {
  id: string
  stage: string
  name: string
  quality_grade: string
  rate_unit: string
  rate_payable_paise: number
}

export interface WorkEntry {
  id: string
  labor_id: string
  labor_name: string
  work_date: string
  time_in: string | null
  time_out: string | null
  stage: string
  work_status: WorkStatus
  payment_status: 'paid' | 'unpaid'
  pay_type: PayType
  days: number | null
  piece_rate_id: string | null
  piece_name: string | null
  quality_grade: string | null
  rate_unit: string | null
  quantity: number | null
  rate_paise: number
  amount_paise: number
  wage_payout_id: string | null
}

export interface Advance {
  id: string
  labor_id: string
  given_on: string
  amount_paise: number
  note: string | null
  created_at: string
}

export interface KycStatus {
  labor_id: string
  labor_name: string
  aadhaar_name: string | null
  aadhaar_last4: string | null
  has_file: boolean
}

export interface Kyc {
  aadhaar_name: string
  aadhaar_number: string
  has_file: boolean
}

export interface PayoutPreview {
  labor_id: string
  labor_name: string
  period_from: string
  period_to: string
  total_days: number
  daily_rate_paise: number
  daily_pay_paise: number
  piece_pay_paise: number
  gross_paise: number
  advance_paise: number
  max_advance_deduction_paise: number
  entry_count: number
}

export interface WagePayout {
  id: string
  labor_id: string
  labor_name: string
  period_from: string
  period_to: string
  total_days: number
  daily_pay_paise: number
  piece_pay_paise: number
  gross_paise: number
  advance_deducted_paise: number
  net_paise: number
  paid_on: string
  created_at: string
}

export interface WagePayoutDetail extends WagePayout {
  entries: WorkEntry[]
}
