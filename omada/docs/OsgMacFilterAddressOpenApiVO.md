# OsgMacFilterAddressOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MacAddress** | **string** | MAC address of the MAC filtering address. Required. | 
**Name** | Pointer to **string** | Name of the MAC filtering address. | [optional] 

## Methods

### NewOsgMacFilterAddressOpenApiVO

`func NewOsgMacFilterAddressOpenApiVO(macAddress string, ) *OsgMacFilterAddressOpenApiVO`

NewOsgMacFilterAddressOpenApiVO instantiates a new OsgMacFilterAddressOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOsgMacFilterAddressOpenApiVOWithDefaults

`func NewOsgMacFilterAddressOpenApiVOWithDefaults() *OsgMacFilterAddressOpenApiVO`

NewOsgMacFilterAddressOpenApiVOWithDefaults instantiates a new OsgMacFilterAddressOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMacAddress

`func (o *OsgMacFilterAddressOpenApiVO) GetMacAddress() string`

GetMacAddress returns the MacAddress field if non-nil, zero value otherwise.

### GetMacAddressOk

`func (o *OsgMacFilterAddressOpenApiVO) GetMacAddressOk() (*string, bool)`

GetMacAddressOk returns a tuple with the MacAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMacAddress

`func (o *OsgMacFilterAddressOpenApiVO) SetMacAddress(v string)`

SetMacAddress sets MacAddress field to given value.


### GetName

`func (o *OsgMacFilterAddressOpenApiVO) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *OsgMacFilterAddressOpenApiVO) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *OsgMacFilterAddressOpenApiVO) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *OsgMacFilterAddressOpenApiVO) HasName() bool`

HasName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


