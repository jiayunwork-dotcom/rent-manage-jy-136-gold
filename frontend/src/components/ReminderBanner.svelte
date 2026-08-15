<script>
  import { onMount } from 'svelte'
  import { fetchData, putData } from '../api.js'

  export let onNavigate
  let reminders = []
  let showReminderList = false

  onMount(async () => {
    await loadReminders()
    setInterval(loadReminders, 60000)
  })

  async function loadReminders() {
    reminders = await fetchData('/contract-reminders/unread')
  }

  async function markAsRead(reminder) {
    await putData(`/contract-reminders/${reminder.id}/read`, {})
    reminders = reminders.filter(r => r.id !== reminder.id)
  }

  function goToContract(contractId) {
    showReminderList = false
    onNavigate('contracts', contractId)
  }

  function getReminderColor(type) {
    if (type.includes('30')) return '#ffc107'
    if (type.includes('15')) return '#fd7e14'
    if (type.includes('7')) return '#dc3545'
    return '#6c757d'
  }
</script>

{#if reminders.length > 0}
  <div style="background: #dc3545; color: white; padding: 12px 20px; position: relative; z-index: 1000;">
    <div style="display: flex; align-items: center; justify-content: space-between; max-width: 1400px; margin: 0 auto;">
      <div style="display: flex; align-items: center; gap: 12px; cursor: pointer;" on:click={() => showReminderList = !showReminderList}>
        <span style="font-size: 20px;">⚠️</span>
        <span style="font-weight: 500;">
          有 {reminders.length} 条合同到期提醒待处理
        </span>
        <span style="font-size: 12px; opacity: 0.8;">(点击展开)</span>
      </div>
      <button 
        on:click={(e) => { e.stopPropagation(); showReminderList = !showReminderList; }}
        style="background: rgba(255,255,255,0.2); border: none; color: white; padding: 6px 12px; border-radius: 4px; cursor: pointer;"
      >
        {showReminderList ? '收起' : '查看详情'}
      </button>
    </div>

    {#if showReminderList}
      <div style="background: white; color: #333; margin-top: 12px; border-radius: 8px; padding: 16px; max-width: 1400px; margin-left: auto; margin-right: auto; box-shadow: 0 4px 12px rgba(0,0,0,0.15);">
        <h3 style="margin: 0 0 16px; font-size: 16px; color: #dc3545;">📋 合同到期提醒列表</h3>
        <div style="display: flex; flex-direction: column; gap: 12px; max-height: 400px; overflow-y: auto;">
          {#each reminders as reminder}
            <div style="display: flex; align-items: center; justify-content: space-between; padding: 12px; background: #f8f9fa; border-radius: 6px; border-left: 4px solid {getReminderColor(reminder.reminder_type)};">
              <div style="flex: 1;">
                <div style="display: flex; align-items: center; gap: 12px; margin-bottom: 4px;">
                  <span style="background: {getReminderColor(reminder.reminder_type)}; color: white; padding: 2px 8px; border-radius: 12px; font-size: 12px; font-weight: 500;">
                    {reminder.reminder_type}
                  </span>
                  <span style="font-weight: 500;">{reminder.contract_number}</span>
                  <span style="color: #666; font-size: 13px;">{reminder.room_number} · {reminder.tenant_name}</span>
                </div>
                <div style="font-size: 13px; color: #666;">
                  合同到期日: <span style="color: #dc3545; font-weight: 500;">{reminder.end_date}</span>
                </div>
              </div>
              <div style="display: flex; gap: 8px;">
                <button 
                  on:click={() => goToContract(reminder.contract_id)}
                  style="background: #007bff; color: white; border: none; padding: 6px 12px; border-radius: 4px; cursor: pointer; font-size: 13px;"
                >
                  查看合同
                </button>
                <button 
                  on:click={() => markAsRead(reminder)}
                  style="background: #6c757d; color: white; border: none; padding: 6px 12px; border-radius: 4px; cursor: pointer; font-size: 13px;"
                >
                  标记已读
                </button>
              </div>
            </div>
          {/each}
        </div>
      </div>
    {/if}
  </div>
{/if}
