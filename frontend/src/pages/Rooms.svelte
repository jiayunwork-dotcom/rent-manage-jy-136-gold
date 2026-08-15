<script>
  import { onMount } from 'svelte'
  import { fetchData, postData } from '../api.js'

  let rooms = []
  let properties = []
  let showModal = false
  let newRoom = {
    property_id: 1,
    room_number: '',
    area: 0,
    base_monthly_rent: 0,
    has_private_bathroom: false,
    furniture_list: '',
    status: 'vacant'
  }

  const statusColors = {
    vacant: { bg: '#d4edda', text: '#155724', label: '空置' },
    rented: { bg: '#cce5ff', text: '#004085', label: '已出租' },
    under_maintenance: { bg: '#fff3cd', text: '#856404', label: '维修中' }
  }

  onMount(async () => {
    rooms = await fetchData('/rooms')
    properties = await fetchData('/properties')
  })

  async function addRoom() {
    await postData('/rooms', newRoom)
    rooms = await fetchData('/rooms')
    showModal = false
    newRoom = { property_id: 1, room_number: '', area: 0, base_monthly_rent: 0, has_private_bathroom: false, furniture_list: '', status: 'vacant' }
  }
</script>

<div>
  <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 30px;">
    <h1 style="color: #2c3e50;">房间管理</h1>
    <button 
      on:click={() => showModal = true}
      style="padding: 10px 20px; background: #007bff; color: white; border: none; border-radius: 4px; cursor: pointer;"
    >
      + 添加房间
    </button>
  </div>

  <div style="background: white; border-radius: 8px; overflow: hidden; box-shadow: 0 2px 4px rgba(0,0,0,0.1);">
    <table style="width: 100%; border-collapse: collapse;">
      <thead>
        <tr style="background: #f8f9fa;">
          <th style="padding: 15px; text-align: left;">房间号</th>
          <th style="padding: 15px; text-align: left;">所属房源</th>
          <th style="padding: 15px; text-align: left;">面积</th>
          <th style="padding: 15px; text-align: left;">月租</th>
          <th style="padding: 15px; text-align: left;">状态</th>
          <th style="padding: 15px; text-align: left;">租客</th>
        </tr>
      </thead>
      <tbody>
        {#each rooms as room}
          <tr style="border-bottom: 1px solid #eee;">
            <td style="padding: 15px; font-weight: 500;">{room.room_number}</td>
            <td style="padding: 15px;">{room.property_name || '-'}</td>
            <td style="padding: 15px;">{room.area}㎡</td>
            <td style="padding: 15px;">¥{room.base_monthly_rent}</td>
            <td style="padding: 15px;">
              <span style="padding: 4px 12px; border-radius: 20px; font-size: 12px; background: {statusColors[room.status].bg}; color: {statusColors[room.status].text};">
                {statusColors[room.status].label}
              </span>
            </td>
            <td style="padding: 15px;">{room.current_tenant_name || '-'}</td>
          </tr>
        {/each}
      </tbody>
    </table>
  </div>

  {#if showModal}
    <div style="position: fixed; inset: 0; background: rgba(0,0,0,0.5); display: flex; align-items: center; justify-content: center; z-index: 1000;">
      <div style="background: white; padding: 30px; border-radius: 8px; width: 400px;">
        <h3 style="margin-bottom: 20px;">添加房间</h3>
        <div style="display: flex; flex-direction: column; gap: 15px;">
          <div>
            <label style="display: block; margin-bottom: 5px; font-size: 14px;">房间号</label>
            <input bind:value={newRoom.room_number} style="width: 100%; padding: 8px; border: 1px solid #ddd; border-radius: 4px;" />
          </div>
          <div>
            <label style="display: block; margin-bottom: 5px; font-size: 14px;">面积(㎡)</label>
            <input type="number" bind:value={newRoom.area} style="width: 100%; padding: 8px; border: 1px solid #ddd; border-radius: 4px;" />
          </div>
          <div>
            <label style="display: block; margin-bottom: 5px; font-size: 14px;">月租金</label>
            <input type="number" bind:value={newRoom.base_monthly_rent} style="width: 100%; padding: 8px; border: 1px solid #ddd; border-radius: 4px;" />
          </div>
          <div>
            <label style="display: block; margin-bottom: 5px; font-size: 14px;">家具配置</label>
            <input bind:value={newRoom.furniture_list} style="width: 100%; padding: 8px; border: 1px solid #ddd; border-radius: 4px;" placeholder="如：床、衣柜、空调..." />
          </div>
          <div style="display: flex; gap: 15px; margin-top: 10px;">
            <button on:click={() => showModal = false} style="flex: 1; padding: 10px; border: 1px solid #ddd; border-radius: 4px; cursor: pointer;">取消</button>
            <button on:click={addRoom} style="flex: 1; padding: 10px; background: #007bff; color: white; border: none; border-radius: 4px; cursor: pointer;">确认</button>
          </div>
        </div>
      </div>
    </div>
  {/if}
</div>
