<script>
  import { onMount } from 'svelte'
  import { fetchData, postData } from '../api.js'

  export let contract
  export let onClose
  export let onRenew
  export let onSettle

  let contractChain = []
  let settlements = []
  let activeTab = 'info'

  const statusColors = {
    pending_sign: { bg: '#fff3cd', text: '#856404', label: '待签署' },
    active: { bg: '#d4edda', text: '#155724', label: '生效中' },
    expired: { bg: '#e2e3e5', text: '#383d41', label: '已到期' },
    terminated: { bg: '#f8d7da', text: '#721c24', label: '已退租' },
    renewed: { bg: '#cce5ff', text: '#004085', label: '已续签' }
  }

  const paymentCycleLabels = {
    monthly: '月付',
    quarterly: '季付',
    half_yearly: '半年付',
    yearly: '年付'
  }

  onMount(async () => {
    if (contract) {
      contractChain = await fetchData(`/contracts/${contract.id}/chain`)
      settlements = await fetchData(`/contracts/${contract.id}/settlements`)
    }
  })

  $: if (contract) {
    loadData()
  }

  async function loadData() {
    if (contract) {
      contractChain = await fetchData(`/contracts/${contract.id}/chain`)
      settlements = await fetchData(`/contracts/${contract.id}/settlements`)
    }
  }

  function handleRenew() {
    onRenew(contract)
  }

  function handleSettle() {
    onSettle(contract)
  }
</script>

{#if contract}
  <div style="position: fixed; top: 0; left: 0; right: 0; bottom: 0; background: rgba(0,0,0,0.5); display: flex; align-items: center; justify-content: center; z-index: 2000;">
    <div style="background: white; border-radius: 12px; width: 90%; max-width: 900px; max-height: 90vh; overflow: hidden; display: flex; flex-direction: column;">
      <div style="padding: 20px 24px; border-bottom: 1px solid #eee; display: flex; align-items: center; justify-content: space-between;">
        <div>
          <h2 style="margin: 0 0 4px; font-size: 20px;">合同详情</h2>
          <div style="display: flex; align-items: center; gap: 12px;">
            <span style="font-size: 14px; color: #666;">{contract.contract_number}</span>
            <span style="padding: 4px 12px; border-radius: 20px; font-size: 12px; background: {statusColors[contract.status].bg}; color: {statusColors[contract.status].text};">
              {statusColors[contract.status].label}
            </span>
          </div>
        </div>
        <button on:click={onClose} style="background: none; border: none; font-size: 24px; cursor: pointer; color: #999;">×</button>
      </div>

      <div style="display: flex; border-bottom: 1px solid #eee;">
        <button 
          on:click={() => activeTab = 'info'}
          style="padding: 12px 20px; border: none; background: {activeTab === 'info' ? '#007bff' : 'transparent'}; color: {activeTab === 'info' ? 'white' : '#333'}; cursor: pointer; font-size: 14px;"
        >
          基本信息
        </button>
        <button 
          on:click={() => activeTab = 'chain'}
          style="padding: 12px 20px; border: none; background: {activeTab === 'chain' ? '#007bff' : 'transparent'}; color: {activeTab === 'chain' ? 'white' : '#333'}; cursor: pointer; font-size: 14px;"
        >
          租约链路 ({contractChain.length})
        </button>
        <button 
          on:click={() => activeTab = 'settlement'}
          style="padding: 12px 20px; border: none; background: {activeTab === 'settlement' ? '#007bff' : 'transparent'}; color: {activeTab === 'settlement' ? 'white' : '#333'}; cursor: pointer; font-size: 14px;"
        >
          退租结算 ({settlements.length})
        </button>
      </div>

      <div style="flex: 1; overflow-y: auto; padding: 24px;">
        {#if activeTab === 'info'}
          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 20px;">
            <div style="background: #f8f9fa; padding: 16px; border-radius: 8px;">
              <div style="font-size: 12px; color: #666; margin-bottom: 4px;">房间</div>
              <div style="font-size: 16px; font-weight: 500;">{contract.room_number}</div>
            </div>
            <div style="background: #f8f9fa; padding: 16px; border-radius: 8px;">
              <div style="font-size: 12px; color: #666; margin-bottom: 4px;">租客</div>
              <div style="font-size: 16px; font-weight: 500;">{contract.tenant_name}</div>
            </div>
            <div style="background: #f8f9fa; padding: 16px; border-radius: 8px;">
              <div style="font-size: 12px; color: #666; margin-bottom: 4px;">租期开始</div>
              <div style="font-size: 16px; font-weight: 500;">{contract.start_date}</div>
            </div>
            <div style="background: #f8f9fa; padding: 16px; border-radius: 8px;">
              <div style="font-size: 12px; color: #666; margin-bottom: 4px;">租期结束</div>
              <div style="font-size: 16px; font-weight: 500;">{contract.end_date}</div>
            </div>
            <div style="background: #f8f9fa; padding: 16px; border-radius: 8px;">
              <div style="font-size: 12px; color: #666; margin-bottom: 4px;">月租金</div>
              <div style="font-size: 16px; font-weight: 500; color: #28a745;">¥{contract.monthly_rent}</div>
            </div>
            <div style="background: #f8f9fa; padding: 16px; border-radius: 8px;">
              <div style="font-size: 12px; color: #666; margin-bottom: 4px;">押金</div>
              <div style="font-size: 16px; font-weight: 500;">¥{contract.deposit_amount}</div>
            </div>
            <div style="background: #f8f9fa; padding: 16px; border-radius: 8px;">
              <div style="font-size: 12px; color: #666; margin-bottom: 4px;">付款周期</div>
              <div style="font-size: 16px; font-weight: 500;">{paymentCycleLabels[contract.payment_cycle] || contract.payment_cycle}</div>
            </div>
            <div style="background: #f8f9fa; padding: 16px; border-radius: 8px;">
              <div style="font-size: 12px; color: #666; margin-bottom: 4px;">押金类型</div>
              <div style="font-size: 16px; font-weight: 500;">{contract.deposit_type}</div>
            </div>
          </div>

          {#if contract.status === 'active'}
            <div style="margin-top: 24px; display: flex; gap: 12px;">
              <button 
                on:click={handleRenew}
                style="flex: 1; padding: 12px; background: #28a745; color: white; border: none; border-radius: 6px; cursor: pointer; font-size: 15px; font-weight: 500;"
              >
                🔄 续签合同
              </button>
              <button 
                on:click={handleSettle}
                style="flex: 1; padding: 12px; background: #dc3545; color: white; border: none; border-radius: 6px; cursor: pointer; font-size: 15px; font-weight: 500;"
              >
                📤 办理退租
              </button>
            </div>
          {/if}
        {:else if activeTab === 'chain'}
          {#if contractChain.length > 0}
            <div style="position: relative;">
              {#each contractChain as item, index}
                <div style="display: flex; gap: 16px; position: relative;">
                  {#if index < contractChain.length - 1}
                    <div style="position: absolute; left: 19px; top: 50px; bottom: -20px; width: 2px; background: #ddd;"></div>
                  {/if}
                  <div style="width: 40px; height: 40px; border-radius: 50%; background: {item.is_current ? '#007bff' : '#ddd'}; color: {item.is_current ? 'white' : '#666'}; display: flex; align-items: center; justify-content: center; font-weight: bold; flex-shrink: 0; z-index: 1;">
                    {index + 1}
                  </div>
                  <div style="flex: 1; background: {item.is_current ? '#e7f3ff' : '#f8f9fa'}; padding: 16px; border-radius: 8px; margin-bottom: 16px; border: 2px solid {item.is_current ? '#007bff' : 'transparent'};">
                    <div style="display: flex; align-items: center; justify-content: space-between; margin-bottom: 8px;">
                      <span style="font-weight: 500; font-size: 15px;">{item.contract_number}</span>
                      <span style="padding: 2px 8px; border-radius: 12px; font-size: 11px; background: {statusColors[item.status].bg}; color: {statusColors[item.status].text};">
                        {statusColors[item.status].label}
                      </span>
                    </div>
                    <div style="font-size: 13px; color: #666; margin-bottom: 4px;">
                      📅 {item.start_date} ~ {item.end_date}
                    </div>
                    <div style="font-size: 13px; color: #333;">
                      💰 月租: ¥{item.monthly_rent} | 押金: ¥{item.deposit_amount}
                    </div>
                    {#if item.is_current}
                      <div style="margin-top: 8px; padding-top: 8px; border-top: 1px dashed #ccc; font-size: 12px; color: #007bff; font-weight: 500;">
                        ⭐ 当前合同
                      </div>
                    {/if}
                  </div>
                </div>
              {/each}
            </div>
          {:else}
            <div style="text-align: center; padding: 40px; color: #999;">
              暂无租约链路信息
            </div>
          {/if}
        {:else if activeTab === 'settlement'}
          {#if settlements.length > 0}
            <div style="display: flex; flex-direction: column; gap: 16px;">
              {#each settlements as settlement}
                <div style="background: #f8f9fa; padding: 20px; border-radius: 8px; border-left: 4px solid #28a745;">
                  <div style="display: flex; align-items: center; justify-content: space-between; margin-bottom: 12px;">
                    <span style="font-weight: 500; font-size: 15px;">退租结算单 #{settlement.id}</span>
                    <span style="font-size: 12px; color: #666;">{settlement.settlement_date}</span>
                  </div>
                  <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 8px; font-size: 13px;">
                    <div>退房日期: {settlement.check_out_date}</div>
                    <div>租客: {settlement.tenant_name}</div>
                    <div>押金原额: <span style="color: #333; font-weight: 500;">¥{settlement.deposit_amount}</span></div>
                    <div>欠费扣除: <span style="color: #dc3545;">-¥{settlement.unpaid_bills}</span></div>
                    <div>损坏赔偿: <span style="color: #dc3545;">-¥{settlement.damage_compensation}</span></div>
                    <div>维修扣除: <span style="color: #dc3545;">-¥{settlement.repair_costs}</span></div>
                    <div style="grid-column: span 2; padding-top: 8px; border-top: 1px solid #ddd; margin-top: 4px;">
                      <span style="font-weight: 500;">实退金额:</span>
                      <span style="color: #28a745; font-weight: bold; font-size: 16px; margin-left: 8px;">¥{settlement.refund_amount}</span>
                    </div>
                    {#if settlement.remarks}
                      <div style="grid-column: span 2; font-size: 12px; color: #666; margin-top: 8px;">
                        备注: {settlement.remarks}
                      </div>
                    {/if}
                  </div>
                </div>
              {/each}
            </div>
          {:else}
            <div style="text-align: center; padding: 40px; color: #999;">
              暂无退租结算记录
            </div>
          {/if}
        {/if}
      </div>
    </div>
  </div>
{/if}
