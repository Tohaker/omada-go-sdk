# GatewaySsidOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **int32** | SSID Entry ID, unified primary ID | [optional] 
**Name** | Pointer to **string** | SSID name. It should contain 1 to 32 UTF-8 characters. | [optional] 
**SsidEntryId** | Pointer to **int32** | SSID Entry ID, kept for backward compatibility and equivalent to id. This field will be removed in a future release; use id instead. | [optional] 
**VlanId** | Pointer to **int32** | SSID VLAN ID. It should be within the range of 1–4094. | [optional] 

## Methods

### NewGatewaySsidOpenApiVO

`func NewGatewaySsidOpenApiVO() *GatewaySsidOpenApiVO`

NewGatewaySsidOpenApiVO instantiates a new GatewaySsidOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGatewaySsidOpenApiVOWithDefaults

`func NewGatewaySsidOpenApiVOWithDefaults() *GatewaySsidOpenApiVO`

NewGatewaySsidOpenApiVOWithDefaults instantiates a new GatewaySsidOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *GatewaySsidOpenApiVO) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *GatewaySsidOpenApiVO) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *GatewaySsidOpenApiVO) SetId(v int32)`

SetId sets Id field to given value.

### HasId

`func (o *GatewaySsidOpenApiVO) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *GatewaySsidOpenApiVO) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *GatewaySsidOpenApiVO) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *GatewaySsidOpenApiVO) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *GatewaySsidOpenApiVO) HasName() bool`

HasName returns a boolean if a field has been set.

### GetSsidEntryId

`func (o *GatewaySsidOpenApiVO) GetSsidEntryId() int32`

GetSsidEntryId returns the SsidEntryId field if non-nil, zero value otherwise.

### GetSsidEntryIdOk

`func (o *GatewaySsidOpenApiVO) GetSsidEntryIdOk() (*int32, bool)`

GetSsidEntryIdOk returns a tuple with the SsidEntryId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSsidEntryId

`func (o *GatewaySsidOpenApiVO) SetSsidEntryId(v int32)`

SetSsidEntryId sets SsidEntryId field to given value.

### HasSsidEntryId

`func (o *GatewaySsidOpenApiVO) HasSsidEntryId() bool`

HasSsidEntryId returns a boolean if a field has been set.

### GetVlanId

`func (o *GatewaySsidOpenApiVO) GetVlanId() int32`

GetVlanId returns the VlanId field if non-nil, zero value otherwise.

### GetVlanIdOk

`func (o *GatewaySsidOpenApiVO) GetVlanIdOk() (*int32, bool)`

GetVlanIdOk returns a tuple with the VlanId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVlanId

`func (o *GatewaySsidOpenApiVO) SetVlanId(v int32)`

SetVlanId sets VlanId field to given value.

### HasVlanId

`func (o *GatewaySsidOpenApiVO) HasVlanId() bool`

HasVlanId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


