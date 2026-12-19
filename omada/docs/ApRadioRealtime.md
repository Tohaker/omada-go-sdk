# ApRadioRealtime

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BusyUtil** | Pointer to **int32** | Busy utilization for MTK devices, unit: percent, value range [0, 100]. | [optional] 
**InterUtil** | Pointer to **int32** | Interference utilization, unit: percent, value range [0, 100]. | [optional] 
**RetryPkts** | Pointer to **int64** | Total retried packets. | [optional] 
**Rx** | Pointer to **int64** | Total RX traffic, unit: Byte. | [optional] 
**RxDropPkts** | Pointer to **int64** | RX dropped packets. | [optional] 
**RxErrPkts** | Pointer to **int64** | RX error packets. | [optional] 
**RxPkts** | Pointer to **int64** | Total RX packets. | [optional] 
**RxRate** | Pointer to **int64** | RX rate calculated by the controller, unit: Byte/s. | [optional] 
**RxRetryPkts** | Pointer to **int64** | RX retried packets. | [optional] 
**RxUtil** | Pointer to **int32** | RX channel utilization, unit: percent, value range [0, 100]. | [optional] 
**Tx** | Pointer to **int64** | Total TX traffic, unit: Byte. | [optional] 
**TxDropPkts** | Pointer to **int64** | TX dropped packets. | [optional] 
**TxErrPkts** | Pointer to **int64** | TX error packets. | [optional] 
**TxPkts** | Pointer to **int64** | Total TX packets. | [optional] 
**TxRate** | Pointer to **int64** | TX rate calculated by the controller, unit: Byte/s. | [optional] 
**TxRetryPkts** | Pointer to **int64** | TX retried packets. | [optional] 
**TxUtil** | Pointer to **int32** | TX channel utilization, unit: percent, value range [0, 100]. | [optional] 

## Methods

### NewApRadioRealtime

`func NewApRadioRealtime() *ApRadioRealtime`

NewApRadioRealtime instantiates a new ApRadioRealtime object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApRadioRealtimeWithDefaults

`func NewApRadioRealtimeWithDefaults() *ApRadioRealtime`

NewApRadioRealtimeWithDefaults instantiates a new ApRadioRealtime object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBusyUtil

`func (o *ApRadioRealtime) GetBusyUtil() int32`

GetBusyUtil returns the BusyUtil field if non-nil, zero value otherwise.

### GetBusyUtilOk

`func (o *ApRadioRealtime) GetBusyUtilOk() (*int32, bool)`

GetBusyUtilOk returns a tuple with the BusyUtil field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBusyUtil

`func (o *ApRadioRealtime) SetBusyUtil(v int32)`

SetBusyUtil sets BusyUtil field to given value.

### HasBusyUtil

`func (o *ApRadioRealtime) HasBusyUtil() bool`

HasBusyUtil returns a boolean if a field has been set.

### GetInterUtil

`func (o *ApRadioRealtime) GetInterUtil() int32`

GetInterUtil returns the InterUtil field if non-nil, zero value otherwise.

### GetInterUtilOk

`func (o *ApRadioRealtime) GetInterUtilOk() (*int32, bool)`

GetInterUtilOk returns a tuple with the InterUtil field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterUtil

`func (o *ApRadioRealtime) SetInterUtil(v int32)`

SetInterUtil sets InterUtil field to given value.

### HasInterUtil

`func (o *ApRadioRealtime) HasInterUtil() bool`

HasInterUtil returns a boolean if a field has been set.

### GetRetryPkts

`func (o *ApRadioRealtime) GetRetryPkts() int64`

GetRetryPkts returns the RetryPkts field if non-nil, zero value otherwise.

### GetRetryPktsOk

`func (o *ApRadioRealtime) GetRetryPktsOk() (*int64, bool)`

GetRetryPktsOk returns a tuple with the RetryPkts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRetryPkts

`func (o *ApRadioRealtime) SetRetryPkts(v int64)`

SetRetryPkts sets RetryPkts field to given value.

### HasRetryPkts

`func (o *ApRadioRealtime) HasRetryPkts() bool`

HasRetryPkts returns a boolean if a field has been set.

### GetRx

`func (o *ApRadioRealtime) GetRx() int64`

GetRx returns the Rx field if non-nil, zero value otherwise.

### GetRxOk

`func (o *ApRadioRealtime) GetRxOk() (*int64, bool)`

GetRxOk returns a tuple with the Rx field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRx

`func (o *ApRadioRealtime) SetRx(v int64)`

SetRx sets Rx field to given value.

### HasRx

`func (o *ApRadioRealtime) HasRx() bool`

HasRx returns a boolean if a field has been set.

### GetRxDropPkts

`func (o *ApRadioRealtime) GetRxDropPkts() int64`

GetRxDropPkts returns the RxDropPkts field if non-nil, zero value otherwise.

### GetRxDropPktsOk

`func (o *ApRadioRealtime) GetRxDropPktsOk() (*int64, bool)`

GetRxDropPktsOk returns a tuple with the RxDropPkts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRxDropPkts

`func (o *ApRadioRealtime) SetRxDropPkts(v int64)`

SetRxDropPkts sets RxDropPkts field to given value.

### HasRxDropPkts

`func (o *ApRadioRealtime) HasRxDropPkts() bool`

HasRxDropPkts returns a boolean if a field has been set.

### GetRxErrPkts

`func (o *ApRadioRealtime) GetRxErrPkts() int64`

GetRxErrPkts returns the RxErrPkts field if non-nil, zero value otherwise.

### GetRxErrPktsOk

`func (o *ApRadioRealtime) GetRxErrPktsOk() (*int64, bool)`

GetRxErrPktsOk returns a tuple with the RxErrPkts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRxErrPkts

`func (o *ApRadioRealtime) SetRxErrPkts(v int64)`

SetRxErrPkts sets RxErrPkts field to given value.

### HasRxErrPkts

`func (o *ApRadioRealtime) HasRxErrPkts() bool`

HasRxErrPkts returns a boolean if a field has been set.

### GetRxPkts

`func (o *ApRadioRealtime) GetRxPkts() int64`

GetRxPkts returns the RxPkts field if non-nil, zero value otherwise.

### GetRxPktsOk

`func (o *ApRadioRealtime) GetRxPktsOk() (*int64, bool)`

GetRxPktsOk returns a tuple with the RxPkts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRxPkts

`func (o *ApRadioRealtime) SetRxPkts(v int64)`

SetRxPkts sets RxPkts field to given value.

### HasRxPkts

`func (o *ApRadioRealtime) HasRxPkts() bool`

HasRxPkts returns a boolean if a field has been set.

### GetRxRate

`func (o *ApRadioRealtime) GetRxRate() int64`

GetRxRate returns the RxRate field if non-nil, zero value otherwise.

### GetRxRateOk

`func (o *ApRadioRealtime) GetRxRateOk() (*int64, bool)`

GetRxRateOk returns a tuple with the RxRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRxRate

`func (o *ApRadioRealtime) SetRxRate(v int64)`

SetRxRate sets RxRate field to given value.

### HasRxRate

`func (o *ApRadioRealtime) HasRxRate() bool`

HasRxRate returns a boolean if a field has been set.

### GetRxRetryPkts

`func (o *ApRadioRealtime) GetRxRetryPkts() int64`

GetRxRetryPkts returns the RxRetryPkts field if non-nil, zero value otherwise.

### GetRxRetryPktsOk

`func (o *ApRadioRealtime) GetRxRetryPktsOk() (*int64, bool)`

GetRxRetryPktsOk returns a tuple with the RxRetryPkts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRxRetryPkts

`func (o *ApRadioRealtime) SetRxRetryPkts(v int64)`

SetRxRetryPkts sets RxRetryPkts field to given value.

### HasRxRetryPkts

`func (o *ApRadioRealtime) HasRxRetryPkts() bool`

HasRxRetryPkts returns a boolean if a field has been set.

### GetRxUtil

`func (o *ApRadioRealtime) GetRxUtil() int32`

GetRxUtil returns the RxUtil field if non-nil, zero value otherwise.

### GetRxUtilOk

`func (o *ApRadioRealtime) GetRxUtilOk() (*int32, bool)`

GetRxUtilOk returns a tuple with the RxUtil field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRxUtil

`func (o *ApRadioRealtime) SetRxUtil(v int32)`

SetRxUtil sets RxUtil field to given value.

### HasRxUtil

`func (o *ApRadioRealtime) HasRxUtil() bool`

HasRxUtil returns a boolean if a field has been set.

### GetTx

`func (o *ApRadioRealtime) GetTx() int64`

GetTx returns the Tx field if non-nil, zero value otherwise.

### GetTxOk

`func (o *ApRadioRealtime) GetTxOk() (*int64, bool)`

GetTxOk returns a tuple with the Tx field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTx

`func (o *ApRadioRealtime) SetTx(v int64)`

SetTx sets Tx field to given value.

### HasTx

`func (o *ApRadioRealtime) HasTx() bool`

HasTx returns a boolean if a field has been set.

### GetTxDropPkts

`func (o *ApRadioRealtime) GetTxDropPkts() int64`

GetTxDropPkts returns the TxDropPkts field if non-nil, zero value otherwise.

### GetTxDropPktsOk

`func (o *ApRadioRealtime) GetTxDropPktsOk() (*int64, bool)`

GetTxDropPktsOk returns a tuple with the TxDropPkts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTxDropPkts

`func (o *ApRadioRealtime) SetTxDropPkts(v int64)`

SetTxDropPkts sets TxDropPkts field to given value.

### HasTxDropPkts

`func (o *ApRadioRealtime) HasTxDropPkts() bool`

HasTxDropPkts returns a boolean if a field has been set.

### GetTxErrPkts

`func (o *ApRadioRealtime) GetTxErrPkts() int64`

GetTxErrPkts returns the TxErrPkts field if non-nil, zero value otherwise.

### GetTxErrPktsOk

`func (o *ApRadioRealtime) GetTxErrPktsOk() (*int64, bool)`

GetTxErrPktsOk returns a tuple with the TxErrPkts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTxErrPkts

`func (o *ApRadioRealtime) SetTxErrPkts(v int64)`

SetTxErrPkts sets TxErrPkts field to given value.

### HasTxErrPkts

`func (o *ApRadioRealtime) HasTxErrPkts() bool`

HasTxErrPkts returns a boolean if a field has been set.

### GetTxPkts

`func (o *ApRadioRealtime) GetTxPkts() int64`

GetTxPkts returns the TxPkts field if non-nil, zero value otherwise.

### GetTxPktsOk

`func (o *ApRadioRealtime) GetTxPktsOk() (*int64, bool)`

GetTxPktsOk returns a tuple with the TxPkts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTxPkts

`func (o *ApRadioRealtime) SetTxPkts(v int64)`

SetTxPkts sets TxPkts field to given value.

### HasTxPkts

`func (o *ApRadioRealtime) HasTxPkts() bool`

HasTxPkts returns a boolean if a field has been set.

### GetTxRate

`func (o *ApRadioRealtime) GetTxRate() int64`

GetTxRate returns the TxRate field if non-nil, zero value otherwise.

### GetTxRateOk

`func (o *ApRadioRealtime) GetTxRateOk() (*int64, bool)`

GetTxRateOk returns a tuple with the TxRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTxRate

`func (o *ApRadioRealtime) SetTxRate(v int64)`

SetTxRate sets TxRate field to given value.

### HasTxRate

`func (o *ApRadioRealtime) HasTxRate() bool`

HasTxRate returns a boolean if a field has been set.

### GetTxRetryPkts

`func (o *ApRadioRealtime) GetTxRetryPkts() int64`

GetTxRetryPkts returns the TxRetryPkts field if non-nil, zero value otherwise.

### GetTxRetryPktsOk

`func (o *ApRadioRealtime) GetTxRetryPktsOk() (*int64, bool)`

GetTxRetryPktsOk returns a tuple with the TxRetryPkts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTxRetryPkts

`func (o *ApRadioRealtime) SetTxRetryPkts(v int64)`

SetTxRetryPkts sets TxRetryPkts field to given value.

### HasTxRetryPkts

`func (o *ApRadioRealtime) HasTxRetryPkts() bool`

HasTxRetryPkts returns a boolean if a field has been set.

### GetTxUtil

`func (o *ApRadioRealtime) GetTxUtil() int32`

GetTxUtil returns the TxUtil field if non-nil, zero value otherwise.

### GetTxUtilOk

`func (o *ApRadioRealtime) GetTxUtilOk() (*int32, bool)`

GetTxUtilOk returns a tuple with the TxUtil field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTxUtil

`func (o *ApRadioRealtime) SetTxUtil(v int32)`

SetTxUtil sets TxUtil field to given value.

### HasTxUtil

`func (o *ApRadioRealtime) HasTxUtil() bool`

HasTxUtil returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


