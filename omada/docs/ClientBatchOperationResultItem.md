# ClientBatchOperationResultItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Active** | **bool** | Online state recorded in the operation snapshot. | 
**AuthStatus** | Pointer to **NullableInt32** | Authentication status, matching the client list. | [optional] 
**Blocked** | **bool** | Blocked state recorded in the operation snapshot. | 
**DeviceCategory** | Pointer to **NullableString** | Device category. | [optional] 
**DeviceType** | Pointer to **NullableString** | Device type. | [optional] 
**ErrorCode** | Pointer to **NullableInt32** | Per-client error code, applicable to failed results only. | [optional] 
**Ip** | Pointer to **NullableString** | Client IP. | [optional] 
**Mac** | **string** | Client MAC in the configured display format. | 
**Name** | Pointer to **NullableString** | Client name. | [optional] 
**Reason** | Pointer to **NullableString** | Failure reason, applicable to failed results only. | [optional] 
**Result** | **string** | Per-client operation result. Supported values: processing: in progress; success: succeeded; failed: failed. | 
**Wireless** | Pointer to **NullableBool** | Whether the client is wireless. | [optional] 

## Methods

### NewClientBatchOperationResultItem

`func NewClientBatchOperationResultItem(active bool, blocked bool, mac string, result string, ) *ClientBatchOperationResultItem`

NewClientBatchOperationResultItem instantiates a new ClientBatchOperationResultItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClientBatchOperationResultItemWithDefaults

`func NewClientBatchOperationResultItemWithDefaults() *ClientBatchOperationResultItem`

NewClientBatchOperationResultItemWithDefaults instantiates a new ClientBatchOperationResultItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetActive

`func (o *ClientBatchOperationResultItem) GetActive() bool`

GetActive returns the Active field if non-nil, zero value otherwise.

### GetActiveOk

`func (o *ClientBatchOperationResultItem) GetActiveOk() (*bool, bool)`

GetActiveOk returns a tuple with the Active field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActive

`func (o *ClientBatchOperationResultItem) SetActive(v bool)`

SetActive sets Active field to given value.


### GetAuthStatus

`func (o *ClientBatchOperationResultItem) GetAuthStatus() int32`

GetAuthStatus returns the AuthStatus field if non-nil, zero value otherwise.

### GetAuthStatusOk

`func (o *ClientBatchOperationResultItem) GetAuthStatusOk() (*int32, bool)`

GetAuthStatusOk returns a tuple with the AuthStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthStatus

`func (o *ClientBatchOperationResultItem) SetAuthStatus(v int32)`

SetAuthStatus sets AuthStatus field to given value.

### HasAuthStatus

`func (o *ClientBatchOperationResultItem) HasAuthStatus() bool`

HasAuthStatus returns a boolean if a field has been set.

### SetAuthStatusNil

`func (o *ClientBatchOperationResultItem) SetAuthStatusNil(b bool)`

 SetAuthStatusNil sets the value for AuthStatus to be an explicit nil

### UnsetAuthStatus
`func (o *ClientBatchOperationResultItem) UnsetAuthStatus()`

UnsetAuthStatus ensures that no value is present for AuthStatus, not even an explicit nil
### GetBlocked

`func (o *ClientBatchOperationResultItem) GetBlocked() bool`

GetBlocked returns the Blocked field if non-nil, zero value otherwise.

### GetBlockedOk

`func (o *ClientBatchOperationResultItem) GetBlockedOk() (*bool, bool)`

GetBlockedOk returns a tuple with the Blocked field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlocked

`func (o *ClientBatchOperationResultItem) SetBlocked(v bool)`

SetBlocked sets Blocked field to given value.


### GetDeviceCategory

`func (o *ClientBatchOperationResultItem) GetDeviceCategory() string`

GetDeviceCategory returns the DeviceCategory field if non-nil, zero value otherwise.

### GetDeviceCategoryOk

`func (o *ClientBatchOperationResultItem) GetDeviceCategoryOk() (*string, bool)`

GetDeviceCategoryOk returns a tuple with the DeviceCategory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceCategory

`func (o *ClientBatchOperationResultItem) SetDeviceCategory(v string)`

SetDeviceCategory sets DeviceCategory field to given value.

### HasDeviceCategory

`func (o *ClientBatchOperationResultItem) HasDeviceCategory() bool`

HasDeviceCategory returns a boolean if a field has been set.

### SetDeviceCategoryNil

`func (o *ClientBatchOperationResultItem) SetDeviceCategoryNil(b bool)`

 SetDeviceCategoryNil sets the value for DeviceCategory to be an explicit nil

### UnsetDeviceCategory
`func (o *ClientBatchOperationResultItem) UnsetDeviceCategory()`

UnsetDeviceCategory ensures that no value is present for DeviceCategory, not even an explicit nil
### GetDeviceType

`func (o *ClientBatchOperationResultItem) GetDeviceType() string`

GetDeviceType returns the DeviceType field if non-nil, zero value otherwise.

### GetDeviceTypeOk

`func (o *ClientBatchOperationResultItem) GetDeviceTypeOk() (*string, bool)`

GetDeviceTypeOk returns a tuple with the DeviceType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceType

`func (o *ClientBatchOperationResultItem) SetDeviceType(v string)`

SetDeviceType sets DeviceType field to given value.

### HasDeviceType

`func (o *ClientBatchOperationResultItem) HasDeviceType() bool`

HasDeviceType returns a boolean if a field has been set.

### SetDeviceTypeNil

`func (o *ClientBatchOperationResultItem) SetDeviceTypeNil(b bool)`

 SetDeviceTypeNil sets the value for DeviceType to be an explicit nil

### UnsetDeviceType
`func (o *ClientBatchOperationResultItem) UnsetDeviceType()`

UnsetDeviceType ensures that no value is present for DeviceType, not even an explicit nil
### GetErrorCode

`func (o *ClientBatchOperationResultItem) GetErrorCode() int32`

GetErrorCode returns the ErrorCode field if non-nil, zero value otherwise.

### GetErrorCodeOk

`func (o *ClientBatchOperationResultItem) GetErrorCodeOk() (*int32, bool)`

GetErrorCodeOk returns a tuple with the ErrorCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorCode

`func (o *ClientBatchOperationResultItem) SetErrorCode(v int32)`

SetErrorCode sets ErrorCode field to given value.

### HasErrorCode

`func (o *ClientBatchOperationResultItem) HasErrorCode() bool`

HasErrorCode returns a boolean if a field has been set.

### SetErrorCodeNil

`func (o *ClientBatchOperationResultItem) SetErrorCodeNil(b bool)`

 SetErrorCodeNil sets the value for ErrorCode to be an explicit nil

### UnsetErrorCode
`func (o *ClientBatchOperationResultItem) UnsetErrorCode()`

UnsetErrorCode ensures that no value is present for ErrorCode, not even an explicit nil
### GetIp

`func (o *ClientBatchOperationResultItem) GetIp() string`

GetIp returns the Ip field if non-nil, zero value otherwise.

### GetIpOk

`func (o *ClientBatchOperationResultItem) GetIpOk() (*string, bool)`

GetIpOk returns a tuple with the Ip field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIp

`func (o *ClientBatchOperationResultItem) SetIp(v string)`

SetIp sets Ip field to given value.

### HasIp

`func (o *ClientBatchOperationResultItem) HasIp() bool`

HasIp returns a boolean if a field has been set.

### SetIpNil

`func (o *ClientBatchOperationResultItem) SetIpNil(b bool)`

 SetIpNil sets the value for Ip to be an explicit nil

### UnsetIp
`func (o *ClientBatchOperationResultItem) UnsetIp()`

UnsetIp ensures that no value is present for Ip, not even an explicit nil
### GetMac

`func (o *ClientBatchOperationResultItem) GetMac() string`

GetMac returns the Mac field if non-nil, zero value otherwise.

### GetMacOk

`func (o *ClientBatchOperationResultItem) GetMacOk() (*string, bool)`

GetMacOk returns a tuple with the Mac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMac

`func (o *ClientBatchOperationResultItem) SetMac(v string)`

SetMac sets Mac field to given value.


### GetName

`func (o *ClientBatchOperationResultItem) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ClientBatchOperationResultItem) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ClientBatchOperationResultItem) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ClientBatchOperationResultItem) HasName() bool`

HasName returns a boolean if a field has been set.

### SetNameNil

`func (o *ClientBatchOperationResultItem) SetNameNil(b bool)`

 SetNameNil sets the value for Name to be an explicit nil

### UnsetName
`func (o *ClientBatchOperationResultItem) UnsetName()`

UnsetName ensures that no value is present for Name, not even an explicit nil
### GetReason

`func (o *ClientBatchOperationResultItem) GetReason() string`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *ClientBatchOperationResultItem) GetReasonOk() (*string, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *ClientBatchOperationResultItem) SetReason(v string)`

SetReason sets Reason field to given value.

### HasReason

`func (o *ClientBatchOperationResultItem) HasReason() bool`

HasReason returns a boolean if a field has been set.

### SetReasonNil

`func (o *ClientBatchOperationResultItem) SetReasonNil(b bool)`

 SetReasonNil sets the value for Reason to be an explicit nil

### UnsetReason
`func (o *ClientBatchOperationResultItem) UnsetReason()`

UnsetReason ensures that no value is present for Reason, not even an explicit nil
### GetResult

`func (o *ClientBatchOperationResultItem) GetResult() string`

GetResult returns the Result field if non-nil, zero value otherwise.

### GetResultOk

`func (o *ClientBatchOperationResultItem) GetResultOk() (*string, bool)`

GetResultOk returns a tuple with the Result field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResult

`func (o *ClientBatchOperationResultItem) SetResult(v string)`

SetResult sets Result field to given value.


### GetWireless

`func (o *ClientBatchOperationResultItem) GetWireless() bool`

GetWireless returns the Wireless field if non-nil, zero value otherwise.

### GetWirelessOk

`func (o *ClientBatchOperationResultItem) GetWirelessOk() (*bool, bool)`

GetWirelessOk returns a tuple with the Wireless field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWireless

`func (o *ClientBatchOperationResultItem) SetWireless(v bool)`

SetWireless sets Wireless field to given value.

### HasWireless

`func (o *ClientBatchOperationResultItem) HasWireless() bool`

HasWireless returns a boolean if a field has been set.

### SetWirelessNil

`func (o *ClientBatchOperationResultItem) SetWirelessNil(b bool)`

 SetWirelessNil sets the value for Wireless to be an explicit nil

### UnsetWireless
`func (o *ClientBatchOperationResultItem) UnsetWireless()`

UnsetWireless ensures that no value is present for Wireless, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


