import type { Meta, StoryObj } from '@storybook/react'
import EmptyState from './EmptyState'

const meta = {
  title: 'Molecules/EmptyState',
  component: EmptyState,
  tags: ['autodocs'],
  args: { title: 'Belum ada data', description: 'Belum ada kendaraan yang sesuai filter Anda.' },
} satisfies Meta<typeof EmptyState>

export default meta
type Story = StoryObj<typeof meta>

export const Default: Story = {}
export const WithDescription: Story = {}
export const WithoutDescription: Story = { args: { description: undefined } }
