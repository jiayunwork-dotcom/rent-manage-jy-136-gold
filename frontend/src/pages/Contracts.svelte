<script>
  import { onMount } from 'svelte'
  import { fetchData } from '../api.js'
  import ContractDetail from '../components/ContractDetail.svelte'
  import RenewContractModal from '../components/RenewContractModal.svelte'
  import SettleContractModal from '../components/SettleContractModal.svelte'

  export let selectedContractId = null
  export let onClearSelection

  let contracts = []
  let statusFilter = ''
  let selectedContract = null
  let showRenewModal = false
  let showSettleModal = false
  let renewContract = null
  let settleContract = null

  const statusColors = {
    pending_sign: { bg: '#fff3cd', text: '#856404', label: '待签署' },
    active: { bg: '#d4edda', text: '#155724', label: '生效中' },
    expired: { bg: '#e2e3e5', text: '#383d41', label: '已到期' },
    terminated: { bg: '#f8d7da', text: '#721c24', label: '已退租' },
    renewed: { bg: '#cce5ff', text: '#004085', label: '已续签' }
  }

  onMount(async () => {
    await loadContracts()
  })

  $: if (selectedContractId) {
    const contract = contracts.find(c => c.id === selectedContractId)
    if (contract) {
      selectedContract = contract
      if (onClearSelection) onClearSelection()
    }
  }

  async function loadContracts() {
    if (statusFilter) {
      contracts = await fetchData(`/contracts?status=${statusFilter}`)
    } else {
      contracts = await fetchData('/contracts')
    }
  }

  async function filterByStatus(status) {
    statusFilter = status
    await loadContracts()
  }

  function viewContract(contract) {
    selectedContract = contract
  }

  function closeDetail() {
    selectedContract = null
  }

  function handleRenew(contract) {
    renewContract = contract
    selectedContract = null
    showRenewModal = true
  }

  function handleSettle(contract) {
    settleContract = contract
    selectedContract = null
    showSettleModal = true
  }

  function closeRenewModal() {
    showRenewModal = false
    renewContract = null
  }

  function closeSettleModal() {
    showSettleModal = false
    settleContract = null
  }

  async function onRenewSuccess() {
    closeRenewModal()
    await loadContracts()
  }

  async function onSettleSuccess() {
    closeSettleModal()
    await loadContracts()
  }

  function getExpirationWarning(days) {
    if (days <= 7) return { color: '#dc3545', urgent: true }
    if (days <= 15) return { color: '#fd7e14', urgent: true }
    if (days <= 30) return { color: '#ffc107', urgent: false }
    return { color: '#6c757d', urgent: false }
  }
</script>

<div>
  <div style="display: flex; align-items: center; justify-content: space-between; margin-bottom: 30px;">
    <h1 style="margin: 0; color: #2c3e50;">合同管理</h1>
  </div>

  <div style="display: flex; gap: 10px; margin-bottom: 20px; flex-wrap: wrap;">
    <button 
      on:click={() => filterByStatus('')}
      style="padding: 8px 16px; border: 1px solid #ddd; border-radius: 4px; cursor: pointer; background: {statusFilter === '' ? '#007bff' : 'white'}; color: {statusFilter === '' ? 'white' : '#333'};"
    >
      全部
    </button>
    <button 
      on:click={() => filterByStatus('active')}
      style="padding: 8px 16px; border: 1px solid #ddd; border-radius: 4px; cursor: pointer; background: {statusFilter === 'active' ? '#007bff' : 'white'}; color: {statusFilter === 'active' ? 'white' : '#333'};"
    >
      生效中
    </button>
    <button 
      on:click={() => filterByStatus('pending_sign')}
      style="padding: 8px 16px; border: 1px solid #ddd; border-radius: 4px; cursor: pointer; background: {statusFilter === 'pending_sign' ? '#007bff' : 'white'}; color: {statusFilter === 'pending_sign' ? 'white' : '#333'};"
    >
      待签署
    </button>
    <button 
      on:click={() => filterByStatus('renewed')}
      style="padding: 8px 16px; border: 1px solid #ddd; border-radius: 4px; cursor: pointer; background: {statusFilter === 'renewed' ? '#007bff' : 'white'}; color: {statusFilter === 'renewed' ? 'white' : '#333'};"
    >
      已续签
    </button>
    <button 
      on:click={() => filterByStatus('expired')}
      style="padding: 8px 16px; border: 1px solid #ddd; border-radius: 4px; cursor: pointer; background: {statusFilter === 'expired' ? '#007bff' : 'white'}; color: {statusFilter === 'expired' ? 'white' : '#333'};"
    >
      已到期
    </button>
    <button 
      on:click={() => filterByStatus('terminated')}
      style="padding: 8px 16px; border: 1px solid #ddd; border-radius: 4px; cursor: pointer; background: {statusFilter === 'terminated' ? '#007bff' : 'white'}; color: {statusFilter === 'terminated' ? 'white' : '#333'};"
    >
      已退租
    </button>
  </div>

  <div style="background: white; border-radius: 8px; overflow: hidden; box-shadow: 0 2px 4px rgba(0,0,0,0.1);">
    <table style="width: 100%; border-collapse: collapse;">
      <thead>
        <tr style="background: #f8f9fa;">
          <th style="padding: 15px; text-align: left;">合同编号</th>
          <th style="padding: 15px; text-align: left;">房间</th>
          <th style="padding: 15px; text-align: left;">租客</th>
          <th style="padding: 15px; text-align: left;">租期</th>
          <th style="padding: 15px; text-align: left;">月租</th>
          <th style="padding: 15px; text-align: left;">押金</th>
          <th style="padding: 15px; text-align: left;">状态</th>
          <th style="padding: 15px; text-align: left;">到期提醒</th>
          <th style="padding: 15px; text-align: left;">操作</th>
        </tr>
      </thead>
      <tbody>
        {#each contracts as contract}
          <tr style="border-bottom: 1px solid #eee; cursor: pointer;" on:click={() => viewContract(contract)}>
            <td style="padding: 15px; font-weight: 500;">{contract.contract_number}</td>
            <td style="padding: 15px;">{contract.room_number}</td>
            <td style="padding: 15px;">{contract.tenant_name}</td>
            <td style="padding: 15px; font-size: 13px;">{contract.start_date}<br>~ {contract.end_date}</td>
            <td style="padding: 15px;">¥{contract.monthly_rent}</td>
            <td style="padding: 15px;">¥{contract.deposit_amount}</td>
            <td style="padding: 15px;">
              <span style="padding: 4px 12px; border-radius: 20px; font-size: 12px; background: {statusColors[contract.status].bg}; color: {statusColors[contract.status].text};">
                {statusColors[contract.status].label}
              </span>
            </td>
            <td style="padding: 15px;">
              {#if contract.status === 'active' && contract.days_until_expiration <= 30}
                <span style="color: {getExpirationWarning(contract.days_until_expiration).color}; font-weight: 500; font-size: 13px;">
                  {#if getExpirationWarning(contract.days_until_expiration).urgent}⚠️ {/if}
                  还有 {contract.days_until_expiration} 天到期
                </span>
              {:else if contract.status === 'active'}
                <span style="color: #6c757d; font-size: 13px;">剩余 {contract.days_until_expiration} 天</span>
              {/if}
            </td>
            <td style="padding: 15px;">
              <div style="display: flex; gap: 6px;" on:click|stopPropagation>
                <button 
                  style="padding: 5px 10px; background: #007bff; color: white; border: none; border-radius: 4px; cursor: pointer; font-size: 12px;"
                  on:click={() => viewContract(contract)}
                >
                  详情
                </button>
                {#if contract.status === 'active'}
                  <button 
                    style="padding: 5px 10px; background: #28a745; color: white; border: none; border-radius: 4px; cursor: pointer; font-size: 12px;"
                    on:click={() => handleRenew(contract)}
                  >
                    续签
                  </button>
                  <button 
                    style="padding: 5px 10px; background: #dc3545; color: white; border: none; border-radius: 4px; cursor: pointer; font-size: 12px;"
                    on:click={() => handleSettle(contract)}
                  >
                    退租
                  </button>
                {/if}
              </div>
            </td>
          </tr>
        {/each}
      </tbody>
    </table>
  </div>

  {#if contracts.length === 0}
    <div style="text-align: center; padding: 60px; color: #999;">
      暂无合同数据
    </div>
  {/if}
</div>

<ContractDetail 
  contract={selectedContract} 
  onClose={closeDetail}
  onRenew={handleRenew}
  onSettle={handleSettle}
/>

{#if showRenewModal}
  <RenewContractModal 
    contract={renewContract}
    onClose={closeRenewModal}
    onSuccess={onRenewSuccess}
  />
{/if}

{#if showSettleModal}
  <SettleContractModal 
    contract={settleContract}
    onClose={closeSettleModal}
    onSuccess={onSettleSuccess}
  />
{/if}
