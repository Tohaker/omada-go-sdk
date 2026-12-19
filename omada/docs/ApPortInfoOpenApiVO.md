# ApPortInfoOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | Port ID. | [optional] 
**LanPort** | Pointer to **string** | Device-reported LAN port name, such as ETH1. | [optional] 
**Name** | Pointer to **string** | Port display name. If null, the LAN port name is displayed. | [optional] 
**OnuId** | Pointer to **string** | ONU ID. | [optional] 
**Port** | Pointer to **int32** | Port number. | [optional] 
**PortType** | Pointer to **int32** | Port type. 0: Ethernet; 1: POTS; 2: SFP. | [optional] 

## Methods

### NewApPortInfoOpenApiVO

`func NewApPortInfoOpenApiVO() *ApPortInfoOpenApiVO`

NewApPortInfoOpenApiVO instantiates a new ApPortInfoOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApPortInfoOpenApiVOWithDefaults

`func NewApPortInfoOpenApiVOWithDefaults() *ApPortInfoOpenApiVO`

NewApPortInfoOpenApiVOWithDefaults instantiates a new ApPortInfoOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ApPortInfoOpenApiVO) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ApPortInfoOpenApiVO) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ApPortInfoOpenApiVO) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ApPortInfoOpenApiVO) HasId() bool`

HasId returns a boolean if a field has been set.

### GetLanPort

`func (o *ApPortInfoOpenApiVO) GetLanPort() string`

GetLanPort returns the LanPort field if non-nil, zero value otherwise.

### GetLanPortOk

`func (o *ApPortInfoOpenApiVO) GetLanPortOk() (*string, bool)`

GetLanPortOk returns a tuple with the LanPort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanPort

`func (o *ApPortInfoOpenApiVO) SetLanPort(v string)`

SetLanPort sets LanPort field to given value.

### HasLanPort

`func (o *ApPortInfoOpenApiVO) HasLanPort() bool`

HasLanPort returns a boolean if a field has been set.

### GetName

`func (o *ApPortInfoOpenApiVO) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ApPortInfoOpenApiVO) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ApPortInfoOpenApiVO) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ApPortInfoOpenApiVO) HasName() bool`

HasName returns a boolean if a field has been set.

### GetOnuId

`func (o *ApPortInfoOpenApiVO) GetOnuId() string`

GetOnuId returns the OnuId field if non-nil, zero value otherwise.

### GetOnuIdOk

`func (o *ApPortInfoOpenApiVO) GetOnuIdOk() (*string, bool)`

GetOnuIdOk returns a tuple with the OnuId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOnuId

`func (o *ApPortInfoOpenApiVO) SetOnuId(v string)`

SetOnuId sets OnuId field to given value.

### HasOnuId

`func (o *ApPortInfoOpenApiVO) HasOnuId() bool`

HasOnuId returns a boolean if a field has been set.

### GetPort

`func (o *ApPortInfoOpenApiVO) GetPort() int32`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *ApPortInfoOpenApiVO) GetPortOk() (*int32, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *ApPortInfoOpenApiVO) SetPort(v int32)`

SetPort sets Port field to given value.

### HasPort

`func (o *ApPortInfoOpenApiVO) HasPort() bool`

HasPort returns a boolean if a field has been set.

### GetPortType

`func (o *ApPortInfoOpenApiVO) GetPortType() int32`

GetPortType returns the PortType field if non-nil, zero value otherwise.

### GetPortTypeOk

`func (o *ApPortInfoOpenApiVO) GetPortTypeOk() (*int32, bool)`

GetPortTypeOk returns a tuple with the PortType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPortType

`func (o *ApPortInfoOpenApiVO) SetPortType(v int32)`

SetPortType sets PortType field to given value.

### HasPortType

`func (o *ApPortInfoOpenApiVO) HasPortType() bool`

HasPortType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


