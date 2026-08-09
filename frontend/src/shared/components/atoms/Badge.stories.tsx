import type { Meta, StoryObj } from '@storybook/react'
import Badge from './Badge'

const meta = {
  title: 'Atoms/Badge',
  component: Badge,
  tags: ['autodocs'],
  args: { label: 'ACTIVE' },
} satisfies Meta<typeof Badge>

export default meta
type Story = StoryObj<typeof meta>

export const Success: Story = { args: { tone: 'success' } }
export const Warning: Story = { args: { tone: 'warning', label: 'LIMITED' } }
export const Danger: Story = { args: { tone: 'danger', label: 'OUT_OF_STOCK' } }
export const Neutral: Story = { args: { tone: 'neutral', label: 'DRAFT' } }
export const Info: Story = { args: { tone: 'info' } }
