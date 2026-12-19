# BatchAdoptResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AdoptErrorCode** | Pointer to **int32** | Adopt result should be a value as follows: 0: Adopt Device Success; -39002: Device adoption failed because the device does not respond to adopt commands; -39003: Failed to adopt the Device. The username or password  is incorrect; -39004: Failed to adopt device; -39005: Failed to adopt this device because the device is not connected; -39329: Failed to link to the uplink AP. | [optional] 
**AdoptErrorMsg** | Pointer to **string** | Adopt error msg | [optional] 
**BatchAdoptId** | Pointer to **string** | Identifier of the batch adopt operation. | [optional] 
**CustomerId** | Pointer to **string** | Customer Id | [optional] 
**Mac** | Pointer to **string** | Device MAC | [optional] 
**Model** | Pointer to **string** | Device model | [optional] 
**ModelVersion** | Pointer to **string** | Device model version | [optional] 
**Name** | Pointer to **string** | Device Name | [optional] 
**Result** | Pointer to **int32** | Adopt result: 0:  success; -1: failed; 1: adopting. | [optional] 
**RetryChances** | Pointer to **int32** | Remaining retry chances for adopting device | [optional] 
**ShowModel** | Pointer to **string** | Device showModel | [optional] 
**SiteId** | Pointer to **string** | Site Id | [optional] 
**Status** | Pointer to **int32** | Status of device,status should be a value as follows: 0:Disconnected;1:Disconnected(Migrating);10:Provisioning;11:Configuring;12:Upgrading;13:Rebooting;14:Connected;15:Connected(Wireless);16:Connected(Migrating);17:Connected(Wireless,Migrating);20:Pending;21:Pending(Wireless);22:Adopting;23:Adopting(Wireless);24:Adopt Failed;25:Adopt Failed(Wireless);26:Managed By Others;27:Managed By Others(Wireless);30:Heartbeat Missed;31:Heartbeat Missed(Wireless);32:Heartbeat Missed(Migrating);33:Heartbeat Missed(Wireless,Migrating);40:Isolated;41:Isolated(Migrating);50:Slice Configuring;100:Repeated;101:Not Initialized;102:Unsupport Firmware | [optional] 
**Type** | Pointer to **string** | Device type | [optional] 
**WaitTime** | Pointer to **int64** | Wait time before retrying device adoption, in seconds. | [optional] 

## Methods

### NewBatchAdoptResult

`func NewBatchAdoptResult() *BatchAdoptResult`

NewBatchAdoptResult instantiates a new BatchAdoptResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBatchAdoptResultWithDefaults

`func NewBatchAdoptResultWithDefaults() *BatchAdoptResult`

NewBatchAdoptResultWithDefaults instantiates a new BatchAdoptResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAdoptErrorCode

`func (o *BatchAdoptResult) GetAdoptErrorCode() int32`

GetAdoptErrorCode returns the AdoptErrorCode field if non-nil, zero value otherwise.

### GetAdoptErrorCodeOk

`func (o *BatchAdoptResult) GetAdoptErrorCodeOk() (*int32, bool)`

GetAdoptErrorCodeOk returns a tuple with the AdoptErrorCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdoptErrorCode

`func (o *BatchAdoptResult) SetAdoptErrorCode(v int32)`

SetAdoptErrorCode sets AdoptErrorCode field to given value.

### HasAdoptErrorCode

`func (o *BatchAdoptResult) HasAdoptErrorCode() bool`

HasAdoptErrorCode returns a boolean if a field has been set.

### GetAdoptErrorMsg

`func (o *BatchAdoptResult) GetAdoptErrorMsg() string`

GetAdoptErrorMsg returns the AdoptErrorMsg field if non-nil, zero value otherwise.

### GetAdoptErrorMsgOk

`func (o *BatchAdoptResult) GetAdoptErrorMsgOk() (*string, bool)`

GetAdoptErrorMsgOk returns a tuple with the AdoptErrorMsg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdoptErrorMsg

`func (o *BatchAdoptResult) SetAdoptErrorMsg(v string)`

SetAdoptErrorMsg sets AdoptErrorMsg field to given value.

### HasAdoptErrorMsg

`func (o *BatchAdoptResult) HasAdoptErrorMsg() bool`

HasAdoptErrorMsg returns a boolean if a field has been set.

### GetBatchAdoptId

`func (o *BatchAdoptResult) GetBatchAdoptId() string`

GetBatchAdoptId returns the BatchAdoptId field if non-nil, zero value otherwise.

### GetBatchAdoptIdOk

`func (o *BatchAdoptResult) GetBatchAdoptIdOk() (*string, bool)`

GetBatchAdoptIdOk returns a tuple with the BatchAdoptId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBatchAdoptId

`func (o *BatchAdoptResult) SetBatchAdoptId(v string)`

SetBatchAdoptId sets BatchAdoptId field to given value.

### HasBatchAdoptId

`func (o *BatchAdoptResult) HasBatchAdoptId() bool`

HasBatchAdoptId returns a boolean if a field has been set.

### GetCustomerId

`func (o *BatchAdoptResult) GetCustomerId() string`

GetCustomerId returns the CustomerId field if non-nil, zero value otherwise.

### GetCustomerIdOk

`func (o *BatchAdoptResult) GetCustomerIdOk() (*string, bool)`

GetCustomerIdOk returns a tuple with the CustomerId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerId

`func (o *BatchAdoptResult) SetCustomerId(v string)`

SetCustomerId sets CustomerId field to given value.

### HasCustomerId

`func (o *BatchAdoptResult) HasCustomerId() bool`

HasCustomerId returns a boolean if a field has been set.

### GetMac

`func (o *BatchAdoptResult) GetMac() string`

GetMac returns the Mac field if non-nil, zero value otherwise.

### GetMacOk

`func (o *BatchAdoptResult) GetMacOk() (*string, bool)`

GetMacOk returns a tuple with the Mac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMac

`func (o *BatchAdoptResult) SetMac(v string)`

SetMac sets Mac field to given value.

### HasMac

`func (o *BatchAdoptResult) HasMac() bool`

HasMac returns a boolean if a field has been set.

### GetModel

`func (o *BatchAdoptResult) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *BatchAdoptResult) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *BatchAdoptResult) SetModel(v string)`

SetModel sets Model field to given value.

### HasModel

`func (o *BatchAdoptResult) HasModel() bool`

HasModel returns a boolean if a field has been set.

### GetModelVersion

`func (o *BatchAdoptResult) GetModelVersion() string`

GetModelVersion returns the ModelVersion field if non-nil, zero value otherwise.

### GetModelVersionOk

`func (o *BatchAdoptResult) GetModelVersionOk() (*string, bool)`

GetModelVersionOk returns a tuple with the ModelVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModelVersion

`func (o *BatchAdoptResult) SetModelVersion(v string)`

SetModelVersion sets ModelVersion field to given value.

### HasModelVersion

`func (o *BatchAdoptResult) HasModelVersion() bool`

HasModelVersion returns a boolean if a field has been set.

### GetName

`func (o *BatchAdoptResult) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *BatchAdoptResult) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *BatchAdoptResult) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *BatchAdoptResult) HasName() bool`

HasName returns a boolean if a field has been set.

### GetResult

`func (o *BatchAdoptResult) GetResult() int32`

GetResult returns the Result field if non-nil, zero value otherwise.

### GetResultOk

`func (o *BatchAdoptResult) GetResultOk() (*int32, bool)`

GetResultOk returns a tuple with the Result field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResult

`func (o *BatchAdoptResult) SetResult(v int32)`

SetResult sets Result field to given value.

### HasResult

`func (o *BatchAdoptResult) HasResult() bool`

HasResult returns a boolean if a field has been set.

### GetRetryChances

`func (o *BatchAdoptResult) GetRetryChances() int32`

GetRetryChances returns the RetryChances field if non-nil, zero value otherwise.

### GetRetryChancesOk

`func (o *BatchAdoptResult) GetRetryChancesOk() (*int32, bool)`

GetRetryChancesOk returns a tuple with the RetryChances field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRetryChances

`func (o *BatchAdoptResult) SetRetryChances(v int32)`

SetRetryChances sets RetryChances field to given value.

### HasRetryChances

`func (o *BatchAdoptResult) HasRetryChances() bool`

HasRetryChances returns a boolean if a field has been set.

### GetShowModel

`func (o *BatchAdoptResult) GetShowModel() string`

GetShowModel returns the ShowModel field if non-nil, zero value otherwise.

### GetShowModelOk

`func (o *BatchAdoptResult) GetShowModelOk() (*string, bool)`

GetShowModelOk returns a tuple with the ShowModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShowModel

`func (o *BatchAdoptResult) SetShowModel(v string)`

SetShowModel sets ShowModel field to given value.

### HasShowModel

`func (o *BatchAdoptResult) HasShowModel() bool`

HasShowModel returns a boolean if a field has been set.

### GetSiteId

`func (o *BatchAdoptResult) GetSiteId() string`

GetSiteId returns the SiteId field if non-nil, zero value otherwise.

### GetSiteIdOk

`func (o *BatchAdoptResult) GetSiteIdOk() (*string, bool)`

GetSiteIdOk returns a tuple with the SiteId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSiteId

`func (o *BatchAdoptResult) SetSiteId(v string)`

SetSiteId sets SiteId field to given value.

### HasSiteId

`func (o *BatchAdoptResult) HasSiteId() bool`

HasSiteId returns a boolean if a field has been set.

### GetStatus

`func (o *BatchAdoptResult) GetStatus() int32`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *BatchAdoptResult) GetStatusOk() (*int32, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *BatchAdoptResult) SetStatus(v int32)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *BatchAdoptResult) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetType

`func (o *BatchAdoptResult) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *BatchAdoptResult) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *BatchAdoptResult) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *BatchAdoptResult) HasType() bool`

HasType returns a boolean if a field has been set.

### GetWaitTime

`func (o *BatchAdoptResult) GetWaitTime() int64`

GetWaitTime returns the WaitTime field if non-nil, zero value otherwise.

### GetWaitTimeOk

`func (o *BatchAdoptResult) GetWaitTimeOk() (*int64, bool)`

GetWaitTimeOk returns a tuple with the WaitTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWaitTime

`func (o *BatchAdoptResult) SetWaitTime(v int64)`

SetWaitTime sets WaitTime field to given value.

### HasWaitTime

`func (o *BatchAdoptResult) HasWaitTime() bool`

HasWaitTime returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


