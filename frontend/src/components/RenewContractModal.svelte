<script>
  import { postData } from '../api.js'

  export let contract
  export let onClose
  export let onSuccess

  let startDate = ''
  let endDate = ''
  let monthlyRent = 0
  let depositAmount = 0
  let paymentCycle = 'monthly'
  let loading = false

  const paymentCycleOptions = [
    { value: 'monthly', label: '月付' },
    { value: 'quarterly', label: '季付' },
    { value: 'half_yearly', label: '半年付' },
    { value: 'yearly', label: '年付' }
  ]

  $: if (contract) {
    startDate = new Date().toISOString().split('T')[0]
    monthlyRent = contract.monthly_rent
    depositAmount = contract.deposit_amount
    paymentCycle = contract.payment_cycle
  }

  $: if (startDate && paymentCycle) {
    const start = new Date(startDate)
    const months = {
      monthly: 1,
      quarterly: 3,
      half_yearly: 6,
      yearly: 12
    }[paymentCycle] || 12
    const end = new Date(start)
    end.setFullYear(end.getFullYear() + 1)
    endDate = end.toISOString().split('T')[0]
  }

  async function handleSubmit() {
    if (!startDate || !endDate || monthlyRent <= 0 || depositAmount < 0) {
      alert('请填写完整信息')
      return
    }

    loading = true
    try {
      const result = await postData('/contracts/renew', {
        original_contract_id: contract.id,
        start_date: startDate,
        end_date: endDate,
        monthly_rent: parseFloat(monthlyRent),
        deposit_amount: parseFloat(depositAmount),
        payment_cycle: paymentCycle
      })
      if (result.error) {
        alert(result.error)
      } else {
        alert('续签成功！新合同编号: ' + result.new_contract_number)
        onSuccess()
      }
    } catch (e) {
      alert('续签失败: ' + e.message)
    } finally {
      loading = false
    }
  }
</script>

{#if contract}
  <div style="position: fixed; top: 0; left: 0; right: 0; bottom: 0; background: rgba(0,0,0,0.5); display: flex; align-items: center; justify-content: center; z-index: 3000;">
    <div style="background: white; border-radius: 12px; width: 90%; max-width: 500px; max-height: 90vh; overflow: hidden; display: flex; flex-direction: column;">
      <div style="padding: 20px 24px; border-bottom: 1px solid #eee; display: flex; align-items: center; justify-content: space-between;">
        <h2 style="margin: 0; font-size: 18px;">🔄 续签合同</h2>
        <button on:click={onClose} style="background: none; border: none; font-size: 24px; cursor: pointer; color: #999;">×</button>
      </div>

      <div style="flex: 1; overflow-y: auto; padding: 24px;">
        <div style="background: #e7f3ff; padding: 12px 16px; border-radius: 8px; margin-bottom: 20px; font-size: 13px; color: #004085;">
          <div style="font-weight: 500; margin-bottom: 4px;">原合同信息</div>
          <div>合同编号: {contract.contract_number}</div>
          <div>房间: {contract.room_number} | 租客: {contract.tenant_name}</div>
          <div>原租期: {contract.start_date} ~ {contract.end_date}</div>
        </div>

        <div style="display: flex; flex-direction: column; gap: 16px;">
          <div>
            <label style="display: block; font-size: 13px; color: #333; margin-bottom: 6px; font-weight: 500;">新合同开始日期</label>
            <input 
              type="date" 
              bind:value={startDate}
              style="width: 100%; padding: 10px 12px; border: 1px solid #ddd; border-radius: 6px; font-size: 14px; box-sizing: border-box;"
            />
          </div>
          <div>
            <label style="display: block; font-size: 13px; color: #333; margin-bottom: 6px; font-weight: 500;">新合同结束日期</label>
            <input 
              type="date" 
              bind:value={endDate}
              style="width: 100%; padding: 10px 12px; border: 1px solid #ddd; border-radius: 6px; font-size: 14px; box-sizing: border-box;"
            />
          </div>
          <div>
            <label style="display: block; font-size: 13px; color: #333; margin-bottom: 6px; font-weight: 500;">月租金 (元)</label>
            <input 
              type="number" 
              bind:value={monthlyRent}
              style="width: 100%; padding: 10px 12px; border: 1px solid #ddd; border-radius: 6px; font-size: 14px; box-sizing: border-box;"
            />
          </div>
          <div>
            <label style="display: block; font-size: 13px; color: #333; margin-bottom: 6px; font-weight: 500;">押金 (元)</label>
            <input 
              type="number" 
              bind:value={depositAmount}
              style="width: 100%; padding: 10px 12px; border: 1px solid #ddd; border-radius: 6px; font-size: 14px; box-sizing: border-box;"
            />
          </div>
          <div>
            <label style="display: block; font-size: 13px; color: #333; margin-bottom: 6px; font-weight: 500;">付款周期</label>
            <select 
              bind:value={paymentCycle}
              style="width: 100%; padding: 10px 12px; border: 1px solid #ddd; border-radius: 6px; font-size: 14px; box-sizing: border-box; background: white;"
            >
              {#each paymentCycleOptions as opt}
                <option value={opt.value}>{opt.label}</option>
              {/each}
            </select>
          </div>
        </div>
      </div>

      <div style="padding: 16px 24px; border-top: 1px solid #eee; display: flex; gap: 12px;">
        <button 
          on:click={onClose}
          style="flex: 1; padding: 10px; background: #f0f0f0; color: #333; border: none; border-radius: 6px; cursor: pointer; font-size: 14px;"
        >
          取消
        </button>
        <button 
          on:click={handleSubmit}
          disabled={loading}
          style="flex: 1; padding: 10px; background: #28a745; color: white; border: none; border-radius: 6px; cursor: pointer; font-size: 14px; font-weight: 500; opacity: {loading ? 0.6 : 1};"
        >
          {loading ? '提交中...' : '确认续签'}
        </button>
      </div>
    </div>
  </div>
{/if}
