# ClientBatchCapabilityResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ConfigCapabilities** | Pointer to [**ClientBatchConfigCapabilities**](ClientBatchConfigCapabilities.md) | Capabilities of individual settings, returned only for CONFIG. | [optional] 
**Operation** | Pointer to **string** | The checked batch operation. | [optional] 
**Supported** | Pointer to **bool** | Whether at least one selected client supports the operation. | [optional] 

## Methods

### NewClientBatchCapabilityResult

`func NewClientBatchCapabilityResult() *ClientBatchCapabilityResult`

NewClientBatchCapabilityResult instantiates a new ClientBatchCapabilityResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClientBatchCapabilityResultWithDefaults

`func NewClientBatchCapabilityResultWithDefaults() *ClientBatchCapabilityResult`

NewClientBatchCapabilityResultWithDefaults instantiates a new ClientBatchCapabilityResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetConfigCapabilities

`func (o *ClientBatchCapabilityResult) GetConfigCapabilities() ClientBatchConfigCapabilities`

GetConfigCapabilities returns the ConfigCapabilities field if non-nil, zero value otherwise.

### GetConfigCapabilitiesOk

`func (o *ClientBatchCapabilityResult) GetConfigCapabilitiesOk() (*ClientBatchConfigCapabilities, bool)`

GetConfigCapabilitiesOk returns a tuple with the ConfigCapabilities field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfigCapabilities

`func (o *ClientBatchCapabilityResult) SetConfigCapabilities(v ClientBatchConfigCapabilities)`

SetConfigCapabilities sets ConfigCapabilities field to given value.

### HasConfigCapabilities

`func (o *ClientBatchCapabilityResult) HasConfigCapabilities() bool`

HasConfigCapabilities returns a boolean if a field has been set.

### GetOperation

`func (o *ClientBatchCapabilityResult) GetOperation() string`

GetOperation returns the Operation field if non-nil, zero value otherwise.

### GetOperationOk

`func (o *ClientBatchCapabilityResult) GetOperationOk() (*string, bool)`

GetOperationOk returns a tuple with the Operation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperation

`func (o *ClientBatchCapabilityResult) SetOperation(v string)`

SetOperation sets Operation field to given value.

### HasOperation

`func (o *ClientBatchCapabilityResult) HasOperation() bool`

HasOperation returns a boolean if a field has been set.

### GetSupported

`func (o *ClientBatchCapabilityResult) GetSupported() bool`

GetSupported returns the Supported field if non-nil, zero value otherwise.

### GetSupportedOk

`func (o *ClientBatchCapabilityResult) GetSupportedOk() (*bool, bool)`

GetSupportedOk returns a tuple with the Supported field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupported

`func (o *ClientBatchCapabilityResult) SetSupported(v bool)`

SetSupported sets Supported field to given value.

### HasSupported

`func (o *ClientBatchCapabilityResult) HasSupported() bool`

HasSupported returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


