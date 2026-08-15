<script>
  import { onMount } from 'svelte'
  import { fetchData } from '../api.js'

  let rooms = []
  let loading = true

  const statusColors = {
    vacant: { bg: '#d4edda', text: '#155724', label: '空置' },
    rented: { bg: '#cce5ff', text: '#004085', label: '已出租' },
    under_maintenance: { bg: '#fff3cd', text: '#856404', label: '维修中' }
  }

  onMount(async () => {
    rooms = await fetchData('/rooms')
    loading = false
  })
</script>

<div>
  <h1 style="margin-bottom: 30px; color: #2c3e50;">房源总览</h1>

  <div style="display: grid; grid-template-columns: repeat(4, 1fr); gap: 20px; margin-bottom: 30px;">
    <div style="background: white; padding: 20px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1);">
      <div style="font-size: 14px; color: #666; margin-bottom: 8px;">总房间数</div>
      <div style="font-size: 32px; font-weight: bold; color: #2c3e50;">{rooms.length}</div>
    </div>
    <div style="background: white; padding: 20px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1);">
      <div style="font-size: 14px; color: #666; margin-bottom: 8px;">已出租</div>
      <div style="font-size: 32px; font-weight: bold; color: #007bff;">{rooms.filter(r => r.status === 'rented').length}</div>
    </div>
    <div style="background: white; padding: 20px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1);">
      <div style="font-size: 14px; color: #666; margin-bottom: 8px;">空置</div>
      <div style="font-size: 32px; font-weight: bold; color: #28a745;">{rooms.filter(r => r.status === 'vacant').length}</div>
    </div>
    <div style="background: white; padding: 20px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1);">
      <div style="font-size: 14px; color: #666; margin-bottom: 8px;">维修中</div>
      <div style="font-size: 32px; font-weight: bold; color: #ffc107;">{rooms.filter(r => r.status === 'under_maintenance').length}</div>
    </div>
  </div>

  <h2 style="margin-bottom: 20px; color: #2c3e50;">房间状态</h2>
  <div style="display: grid; grid-template-columns: repeat(auto-fill, minmax(280px, 1fr)); gap: 20px;">
    {#each rooms as room}
      <div style="background: white; padding: 20px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1);">
        <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 15px;">
          <h3 style="font-size: 18px;">{room.room_number}</h3>
          <span style="padding: 4px 12px; border-radius: 20px; font-size: 12px; background: {statusColors[room.status].bg}; color: {statusColors[room.status].text};">
            {statusColors[room.status].label}
          </span>
        </div>
        <div style="color: #666; font-size: 14px; line-height: 1.8;">
          <div>🏠 {room.property_name || '未分配房源'}</div>
          <div>📐 {room.area}㎡</div>
          <div>💰 ¥{room.base_monthly_rent}/月</div>
          <div>🧑 {room.current_tenant_name || '无租客'}</div>
        </div>
      </div>
    {/each}
  </div>

  {#if loading}
    <div style="text-align: center; padding: 40px; color: #666;">加载中...</div>
  {/if}
</div>
