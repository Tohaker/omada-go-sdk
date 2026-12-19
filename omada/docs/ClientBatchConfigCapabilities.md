# ClientBatchConfigCapabilities

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**LockToAp** | Pointer to **bool** | Whether at least one selected client is wireless and not blocked. Site entry limits and target AP availability are checked separately. | [optional] 

## Methods

### NewClientBatchConfigCapabilities

`func NewClientBatchConfigCapabilities() *ClientBatchConfigCapabilities`

NewClientBatchConfigCapabilities instantiates a new ClientBatchConfigCapabilities object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClientBatchConfigCapabilitiesWithDefaults

`func NewClientBatchConfigCapabilitiesWithDefaults() *ClientBatchConfigCapabilities`

NewClientBatchConfigCapabilitiesWithDefaults instantiates a new ClientBatchConfigCapabilities object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLockToAp

`func (o *ClientBatchConfigCapabilities) GetLockToAp() bool`

GetLockToAp returns the LockToAp field if non-nil, zero value otherwise.

### GetLockToApOk

`func (o *ClientBatchConfigCapabilities) GetLockToApOk() (*bool, bool)`

GetLockToApOk returns a tuple with the LockToAp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLockToAp

`func (o *ClientBatchConfigCapabilities) SetLockToAp(v bool)`

SetLockToAp sets LockToAp field to given value.

### HasLockToAp

`func (o *ClientBatchConfigCapabilities) HasLockToAp() bool`

HasLockToAp returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


