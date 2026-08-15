<script>
  import { onMount } from 'svelte'
  import { fetchData, putData } from '../api.js'

  let tickets = []
  let statusFilter = ''

  const statusColors = {
    submitted: { bg: '#fff3cd', text: '#856404', label: '已提交' },
    confirmed: { bg: '#cce5ff', text: '#004085', label: '已确认' },
    in_progress: { bg: '#e7f3ff', text: '#0066cc', label: '维修中' },
    completed: { bg: '#d4edda', text: '#155724', label: '已完成' },
    closed: { bg: '#e2e3e5', text: '#383d41', label: '已关闭' }
  }

  const statusFlow = {
    submitted: 'confirmed',
    confirmed: 'in_progress',
    in_progress: 'completed',
    completed: 'closed'
  }

  onMount(async () => {
    tickets = await fetchData('/repair-tickets')
  })

  async function filterByStatus(status) {
    statusFilter = status
    if (status) {
      tickets = await fetchData(`/repair-tickets?status=${status}`)
    } else {
      tickets = await fetchData('/repair-tickets')
    }
  }

  async function updateStatus(ticket) {
    const nextStatus = statusFlow[ticket.status]
    if (nextStatus) {
      await putData(`/repair-tickets/${ticket.id}`, {
        ...ticket,
        status: nextStatus
      })
      tickets = await fetchData('/repair-tickets')
    }
  }
</script>

<div>
  <h1 style="margin-bottom: 30px; color: #2c3e50;">维修工单</h1>

  <div style="display: flex; gap: 10px; margin-bottom: 20px;">
    {#each ['', 'submitted', 'confirmed', 'in_progress', 'completed', 'closed'] as status}
      <button 
        on:click={() => filterByStatus(status)}
        style="padding: 8px 16px; border: 1px solid #ddd; border-radius: 4px; cursor: pointer; background: {statusFilter === status ? '#007bff' : 'white'}; color: {statusFilter === status ? 'white' : '#333'};"
      >
        {status === '' ? '全部' : statusColors[status].label}
      </button>
    {/each}
  </div>

  <div style="display: grid; grid-template-columns: repeat(5, 1fr); gap: 20px;">
    {#each ['submitted', 'confirmed', 'in_progress', 'completed', 'closed'] as status}
      <div>
        <div style="padding: 10px; background: {statusColors[status].bg}; color: {statusColors[status].text}; border-radius: 4px; margin-bottom: 15px; font-weight: 500;">
          {statusColors[status].label} ({tickets.filter(t => t.status === status).length})
        </div>
        <div style="display: flex; flex-direction: column; gap: 10px;">
          {#each tickets.filter(t => t.status === status) as ticket}
            <div style="background: white; padding: 15px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1);">
              <div style="font-weight: 500; margin-bottom: 8px;">{ticket.title}</div>
              <div style="font-size: 13px; color: #666; margin-bottom: 10px;">
                🏠 {ticket.room_number} | 🧑 {ticket.tenant_name}
              </div>
              <div style="font-size: 13px; color: #666; margin-bottom: 10px; line-height: 1.4;">
                {ticket.description}
              </div>
              {#if ticket.status !== 'closed'}
                <button 
                  on:click={() => updateStatus(ticket)}
                  style="width: 100%; padding: 6px; background: #007bff; color: white; border: none; border-radius: 4px; cursor: pointer; font-size: 12px;"
                >
                  → {statusColors[statusFlow[ticket.status]].label}
                </button>
              {/if}
            </div>
          {/each}
        </div>
      </div>
    {/each}
  </div>
</div>
