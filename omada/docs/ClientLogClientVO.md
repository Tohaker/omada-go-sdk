# ClientLogClientVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Mac** | Pointer to **string** | Client MAC address. | [optional] 
**Manager** | Pointer to **bool** | Whether the client is managed. | [optional] 
**Name** | Pointer to **string** | Client name. | [optional] 
**Type** | Pointer to **string** | Client type. | [optional] 

## Methods

### NewClientLogClientVO

`func NewClientLogClientVO() *ClientLogClientVO`

NewClientLogClientVO instantiates a new ClientLogClientVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClientLogClientVOWithDefaults

`func NewClientLogClientVOWithDefaults() *ClientLogClientVO`

NewClientLogClientVOWithDefaults instantiates a new ClientLogClientVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMac

`func (o *ClientLogClientVO) GetMac() string`

GetMac returns the Mac field if non-nil, zero value otherwise.

### GetMacOk

`func (o *ClientLogClientVO) GetMacOk() (*string, bool)`

GetMacOk returns a tuple with the Mac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMac

`func (o *ClientLogClientVO) SetMac(v string)`

SetMac sets Mac field to given value.

### HasMac

`func (o *ClientLogClientVO) HasMac() bool`

HasMac returns a boolean if a field has been set.

### GetManager

`func (o *ClientLogClientVO) GetManager() bool`

GetManager returns the Manager field if non-nil, zero value otherwise.

### GetManagerOk

`func (o *ClientLogClientVO) GetManagerOk() (*bool, bool)`

GetManagerOk returns a tuple with the Manager field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetManager

`func (o *ClientLogClientVO) SetManager(v bool)`

SetManager sets Manager field to given value.

### HasManager

`func (o *ClientLogClientVO) HasManager() bool`

HasManager returns a boolean if a field has been set.

### GetName

`func (o *ClientLogClientVO) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ClientLogClientVO) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ClientLogClientVO) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ClientLogClientVO) HasName() bool`

HasName returns a boolean if a field has been set.

### GetType

`func (o *ClientLogClientVO) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ClientLogClientVO) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ClientLogClientVO) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *ClientLogClientVO) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


