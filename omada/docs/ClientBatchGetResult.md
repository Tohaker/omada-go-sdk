# ClientBatchGetResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Active** | Pointer to **bool** | Whether the client is currently online. | [optional] 
**DeviceType** | Pointer to **string** | Device type, for icon rendering. | [optional] 
**Ip** | Pointer to **string** | Client&#39;s current IP address. Empty string if the client has none assigned. | [optional] 
**Mac** | Pointer to **string** | Client MAC address. | [optional] 
**Manager** | Pointer to **bool** | Whether this is the client the requesting admin is currently connected from — same meaning as every other manager field returned elsewhere in this API. | [optional] 
**Model** | Pointer to **string** | Device model, for icon rendering — the display model (admin-corrected if one was set, otherwise auto-detected). | [optional] 
**Name** | Pointer to **string** | Client display name. | [optional] 
**ParentId** | Pointer to **string** | MAC address of the device (AP/switch/gateway) this client connects through. Despite the field name, the value is a MAC address, not a numeric/opaque id. | [optional] 
**Wireless** | Pointer to **bool** | True if the client connects wirelessly. | [optional] 

## Methods

### NewClientBatchGetResult

`func NewClientBatchGetResult() *ClientBatchGetResult`

NewClientBatchGetResult instantiates a new ClientBatchGetResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClientBatchGetResultWithDefaults

`func NewClientBatchGetResultWithDefaults() *ClientBatchGetResult`

NewClientBatchGetResultWithDefaults instantiates a new ClientBatchGetResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetActive

`func (o *ClientBatchGetResult) GetActive() bool`

GetActive returns the Active field if non-nil, zero value otherwise.

### GetActiveOk

`func (o *ClientBatchGetResult) GetActiveOk() (*bool, bool)`

GetActiveOk returns a tuple with the Active field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActive

`func (o *ClientBatchGetResult) SetActive(v bool)`

SetActive sets Active field to given value.

### HasActive

`func (o *ClientBatchGetResult) HasActive() bool`

HasActive returns a boolean if a field has been set.

### GetDeviceType

`func (o *ClientBatchGetResult) GetDeviceType() string`

GetDeviceType returns the DeviceType field if non-nil, zero value otherwise.

### GetDeviceTypeOk

`func (o *ClientBatchGetResult) GetDeviceTypeOk() (*string, bool)`

GetDeviceTypeOk returns a tuple with the DeviceType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceType

`func (o *ClientBatchGetResult) SetDeviceType(v string)`

SetDeviceType sets DeviceType field to given value.

### HasDeviceType

`func (o *ClientBatchGetResult) HasDeviceType() bool`

HasDeviceType returns a boolean if a field has been set.

### GetIp

`func (o *ClientBatchGetResult) GetIp() string`

GetIp returns the Ip field if non-nil, zero value otherwise.

### GetIpOk

`func (o *ClientBatchGetResult) GetIpOk() (*string, bool)`

GetIpOk returns a tuple with the Ip field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIp

`func (o *ClientBatchGetResult) SetIp(v string)`

SetIp sets Ip field to given value.

### HasIp

`func (o *ClientBatchGetResult) HasIp() bool`

HasIp returns a boolean if a field has been set.

### GetMac

`func (o *ClientBatchGetResult) GetMac() string`

GetMac returns the Mac field if non-nil, zero value otherwise.

### GetMacOk

`func (o *ClientBatchGetResult) GetMacOk() (*string, bool)`

GetMacOk returns a tuple with the Mac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMac

`func (o *ClientBatchGetResult) SetMac(v string)`

SetMac sets Mac field to given value.

### HasMac

`func (o *ClientBatchGetResult) HasMac() bool`

HasMac returns a boolean if a field has been set.

### GetManager

`func (o *ClientBatchGetResult) GetManager() bool`

GetManager returns the Manager field if non-nil, zero value otherwise.

### GetManagerOk

`func (o *ClientBatchGetResult) GetManagerOk() (*bool, bool)`

GetManagerOk returns a tuple with the Manager field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetManager

`func (o *ClientBatchGetResult) SetManager(v bool)`

SetManager sets Manager field to given value.

### HasManager

`func (o *ClientBatchGetResult) HasManager() bool`

HasManager returns a boolean if a field has been set.

### GetModel

`func (o *ClientBatchGetResult) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *ClientBatchGetResult) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *ClientBatchGetResult) SetModel(v string)`

SetModel sets Model field to given value.

### HasModel

`func (o *ClientBatchGetResult) HasModel() bool`

HasModel returns a boolean if a field has been set.

### GetName

`func (o *ClientBatchGetResult) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ClientBatchGetResult) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ClientBatchGetResult) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ClientBatchGetResult) HasName() bool`

HasName returns a boolean if a field has been set.

### GetParentId

`func (o *ClientBatchGetResult) GetParentId() string`

GetParentId returns the ParentId field if non-nil, zero value otherwise.

### GetParentIdOk

`func (o *ClientBatchGetResult) GetParentIdOk() (*string, bool)`

GetParentIdOk returns a tuple with the ParentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentId

`func (o *ClientBatchGetResult) SetParentId(v string)`

SetParentId sets ParentId field to given value.

### HasParentId

`func (o *ClientBatchGetResult) HasParentId() bool`

HasParentId returns a boolean if a field has been set.

### GetWireless

`func (o *ClientBatchGetResult) GetWireless() bool`

GetWireless returns the Wireless field if non-nil, zero value otherwise.

### GetWirelessOk

`func (o *ClientBatchGetResult) GetWirelessOk() (*bool, bool)`

GetWirelessOk returns a tuple with the Wireless field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWireless

`func (o *ClientBatchGetResult) SetWireless(v bool)`

SetWireless sets Wireless field to given value.

### HasWireless

`func (o *ClientBatchGetResult) HasWireless() bool`

HasWireless returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


